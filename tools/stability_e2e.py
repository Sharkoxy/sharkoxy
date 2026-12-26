import json,urllib.request,re,time,sys,subprocess,os
SP=os.environ.get("SX_TOOLS", os.path.dirname(os.path.abspath(__file__)))
D=os.environ.get("SHARKOXY_DATA","/tmp/sx")
h=urllib.request.urlopen(urllib.request.Request("http://127.0.0.1:17800/")).read().decode()
tok=re.search(r'[0-9a-f]{32}',h).group(0)
def call(p,body=None):
    r=urllib.request.Request("http://127.0.0.1:17800"+p,data=json.dumps(body).encode() if body is not None else (b"{}" if p!="/api/state" else None),headers={"X-Token":tok})
    return json.load(urllib.request.urlopen(r))
def api():
    cfg=json.load(open(D+"/config.json")); return cfg["experimental"]["clash_api"]["external_controller"]
def ctl(q): return urllib.request.urlopen("http://%s/__ctl?%s"%(api(),q)).read()
def stats(): return json.load(urllib.request.urlopen("http://%s/__stats"%api()))
def st():
    s=call("/api/state"); ds={n['id']:n['delay'] for n in s['nodes']}
    return s,ds
def wait(cond,t,label):
    t0=time.time()
    while time.time()-t0<t:
        s,ds=st()
        if cond(s,ds): print("  ok:",label,"after %.1fs"%(time.time()-t0)); return s,ds
        time.sleep(.5)
    print("  FAIL:",label); s,ds=st(); print("   state:",s['connected'],s['busy'],s['active'],s.get('netDown')); return s,ds
call("/api/subscription",{"input":open(SP+"/sample-links.txt").read()}); time.sleep(2)
call("/api/settings",{"checkSecs":15}); t0=time.time(); call("/api/connect")
print("A. connect picks the fastest by itself")
s,ds=wait(lambda s,ds: s['connected'] and not s['busy'] and s['active'] and ds.get(s['active'],0)>0,40,"connected with a working active node")
print("   active",s['active'],ds[s['active']],"ms; mixed port",s['proxy'])
fast=min((d,i) for i,d in ds.items() if d>0); print("   fastest known",fast)
wait(lambda s,ds: not s['testing'],30,"refine finished")
s,ds=st(); print("   active now",s['active'],"fastest",min((d,i) for i,d in ds.items() if d>0))
puts0=stats()["puts"]; print("   selector PUTs so far",puts0)
print("B. active server dies -> fail over without any click")
dead=s['active']; ctl("dead="+dead)
s,ds=wait(lambda s,ds: s['active']!=dead and ds.get(s['active'],0)>0,40,"moved off %s"%dead)
print("   now on",s['active'],ds.get(s['active']),"deletes",stats()["deletes"])
print("C. core process killed -> restarts by itself")
ctl("")
subprocess.run(["pkill","-f","fakecore/sing-box run"])
time.sleep(1); s,_=st(); print("   right after kill: connected",s['connected'],"busy",s['busy'])
s,ds=wait(lambda s,ds: s['connected'] and not s['busy'] and s['active'] and ds.get(s['active'],0)>0,60,"recovered and connected")
print("B2. active becomes much slower -> moves to the faster one (no connection kill)")
s,ds=st(); cur=s['active']; d0=stats()["deletes"]
ctl("slow=%s:900"%cur)
s,ds=wait(lambda s,ds: s['active']!=cur and ds.get(s['active'],0)>0,70,"moved off slow %s"%cur)
print("   now on",s['active'],ds.get(s['active']),"ms; deletes before/after",d0,stats()["deletes"],"(no kill expected)")
ctl("")
print("D. hysteresis: a slightly faster server must not cause a switch")
wait(lambda s,ds: not s['testing'],30,"idle")
s,ds=st(); cur=s['active']; p0=stats()["puts"]
other=[i for i,d in ds.items() if d>0 and i!=cur][0]
ctl("slow=%s:%d"%(other,max(1,ds[cur]-10)))
call("/api/test"); time.sleep(12)
print("   PUTs before/after",p0,stats()["puts"],"active",st()[0]['active'],"(should be unchanged)")
print("E. everything dies (local network down) -> no flapping, recovers when back")
allids=",".join(i for i in ds); ctl("dead="+allids)
time.sleep(25); s,ds=st(); print("   netDown",s.get('netDown'),"connected",s['connected'],"PUTs",stats()["puts"])
ctl(""); 
s,ds=wait(lambda s,ds: ds.get(s['active'],0)>0 and not s.get('netDown'),90,"servers back, active usable")
print("done")
