import com.b4n1.secrets.SecretsClient;

/** Consumer probe for the real-install smoke: compiled against the built jar. */
public final class Smoke {
    public static void main(String[] args) throws Exception {
        String version = new SecretsClient().version();
        if (version == null || version.isEmpty()) {
            throw new IllegalStateException("the installed engine answered an empty version");
        }
        System.out.println("ok");
    }
}
