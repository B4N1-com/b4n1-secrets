import com.b4n1.secrets.SecretsClient;
import java.io.File;
public final class ListMeta {
    public static void main(String[] args) throws Exception {
        SecretsClient c = new SecretsClient();
        File d = new File(System.getProperty("java.io.tmpdir"), "vault_" + System.currentTimeMillis());
        d.mkdirs();
        c.init(d.getAbsolutePath(), "testpassphrase123");
        c.unlock(d.getAbsolutePath(), "testpassphrase123");
        c.set(d.getAbsolutePath(), "meta_key", "meta_val", false);
        String l = c.list(d.getAbsolutePath(), true);
        System.out.println("list meta: " + l);
        System.out.println("OK");
    }
}