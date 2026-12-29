import com.b4n1.secrets.SecretsClient;
import java.io.File;
public final class Remove {
    public static void main(String[] args) throws Exception {
        SecretsClient c = new SecretsClient();
        File d = new File(System.getProperty("java.io.tmpdir"), "vault_" + System.currentTimeMillis());
        d.mkdirs();
        c.init(d.getAbsolutePath(), "testpassphrase123");
        c.unlock(d.getAbsolutePath(), "testpassphrase123");
        c.set(d.getAbsolutePath(), "toremove", "val", false);
        SecretsClient.Result r = c.remove(d.getAbsolutePath(), "toremove");
        System.out.println("remove rc: " + r.exitCode);
        System.out.println("OK");
    }
}