import com.b4n1.secrets.SecretsClient;
import java.io.File;
public final class InitVault {
    public static void main(String[] args) throws Exception {
        SecretsClient c = new SecretsClient();
        File d = new File(System.getProperty("java.io.tmpdir"), "vault_" + System.currentTimeMillis());
        d.mkdirs();
        SecretsClient.Result r = c.init(d.getAbsolutePath(), "testpassphrase123");
        System.out.println("init rc: " + r.exitCode);
        if (r.exitCode != 0) throw new IllegalStateException("init failed: " + r.stderr);
        System.out.println("OK");
    }
}