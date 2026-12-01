package hev.htproxy;

/** JNI bridge to hev-socks5-tunnel (the class name and package are fixed by the native library). */
public class TProxyService {
    static {
        System.loadLibrary("hev-socks5-tunnel");
    }

    public static native void TProxyStartService(String configPath, int fd);

    public static native void TProxyStopService();

    public static native long[] TProxyGetStats();
}
