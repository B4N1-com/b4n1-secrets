import com.b4n1.secrets.SecretsClient;
import java.io.File;
public final class SetTags {
    public static void main(String[] args) throws Exception {
        SecretsClient c = new SecretsClient();
        File d = new File(System.getProperty("java.io.tmpdir"), "vault_" + System.currentTimeMillis());
        d.mkdirs();
        c.init(d.getAbsolutePath(), "testpassphrase123");
        c.unlock(d.getAbsolutePath(), "testpassphrase123");
        SecretsClient.Result r = c.set(d.getAbsolutePath(), "tagged", "value", false);
        System.out.println("set rc: " + r.exitCode);
        String v = c.get(d.getAbsolutePath(), "tagged");
        System.out.println("get: " + v);
        if (!v.contains("value")) throw new IllegalStateException("mismatch");
        System.out.println("OK");
    }
}