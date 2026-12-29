import com.b4n1.secrets.SecretsClient;
public final class Main {
    public static void main(String[] args) throws Exception {
        SecretsClient c = new SecretsClient();
        String v = c.version().trim();
        System.out.println("binary version: " + v);
        if (v.isEmpty()) throw new IllegalStateException("no version");
        System.out.println("OK");
    }
}