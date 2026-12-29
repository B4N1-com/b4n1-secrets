import com.b4n1.secrets.SecretsClient;
public final class Main {
    public static void main(String[] args) throws Exception {
        SecretsClient c = new SecretsClient();
        String h = c.runRaw(null, "--help").stdout;
        System.out.println("help length: " + h.length());
        if (h.isEmpty()) throw new IllegalStateException("no help");
        System.out.println("OK");
    }
}