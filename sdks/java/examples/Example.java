import com.b4n1.secrets.SecretsClient;

import java.nio.file.Files;

/**
 * b4n1-secrets: init a vault, set one secret, read it back. Offline.
 *
 * The passphrase here is a throwaway for a temp directory: a real vault's
 * passphrase belongs to its owner and is never scripted.
 */
public final class Example {
    public static void main(String[] args) throws Exception {
        String root = Files.createTempDirectory("b4n1secrets-java-").toString();
        SecretsClient client = new SecretsClient();

        SecretsClient.Result init = client.init(root, "example-passphrase");
        if (!init.ok()) {
            throw new IllegalStateException("init failed: " + init.stderr);
        }
        SecretsClient.Result unlock = client.unlock(root, "example-passphrase");
        if (!unlock.ok()) {
            throw new IllegalStateException("unlock failed: " + unlock.stderr);
        }

        SecretsClient.Result set = client.set(root, "GREETING", "hello", false);
        if (!set.ok()) {
            throw new IllegalStateException("set failed: " + set.stderr);
        }
        if (!"hello".equals(client.get(root, "GREETING"))) {
            throw new IllegalStateException("get returned the wrong value");
        }

        client.close(root);

        System.out.println("b4n1-secrets " + SecretsClient.SDK_VERSION + " vault round-trip OK");
    }
}
