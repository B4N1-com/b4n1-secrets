import com.b4n1.secrets.SecretsClient;
import java.io.File;
public final class List {
    public static void main(String[] args) throws Exception {
        SecretsClient c = new SecretsClient();
        File d = new File(System.getProperty("java.io.tmpdir"), "vault_" + System.currentTimeMillis());
        d.mkdirs();
        c.init(d.getAbsolutePath(), "testpassphrase123");
        c.unlock(d.getAbsolutePath(), "testpassphrase123");
        c.set(d.getAbsolutePath(), "key1", "val1", false);
        String l = c.list(d.getAbsolutePath(), false);
        System.out.println("list: " + l);
        if (l.isEmpty()) throw new IllegalStateException("empty list");
        System.out.println("OK");
    }
}