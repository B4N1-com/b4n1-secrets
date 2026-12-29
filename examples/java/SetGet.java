import com.b4n1.secrets.SecretsClient;
import java.io.File;
public final class SetGet {
    public static void main(String[] args) throws Exception {
        SecretsClient c = new SecretsClient();
        File d = new File(System.getProperty("java.io.tmpdir"), "vault_" + System.currentTimeMillis());
        d.mkdirs();
        c.init(d.getAbsolutePath(), "testpassphrase123");
        c.unlock(d.getAbsolutePath(), "testpassphrase123");
        SecretsClient.Result r = c.set(d.getAbsolutePath(), "mykey", "myvalue", false);
        System.out.println("set rc: " + r.exitCode);
        String v = c.get(d.getAbsolutePath(), "mykey");
        System.out.println("get: " + v);
        if (!v.contains("myvalue")) throw new IllegalStateException("get mismatch");
        System.out.println("OK");
    }
}