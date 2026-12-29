import com.b4n1.secrets.SecretsClient;
import java.io.File;
public final class Close {
    public static void main(String[] args) throws Exception {
        SecretsClient c = new SecretsClient();
        File d = new File(System.getProperty("java.io.tmpdir"), "vault_" + System.currentTimeMillis());
        d.mkdirs();
        c.init(d.getAbsolutePath(), "testpassphrase123");
        c.unlock(d.getAbsolutePath(), "testpassphrase123");
        String r = c.close(d.getAbsolutePath());
        System.out.println("close: " + r.trim());
        System.out.println("OK");
    }
}