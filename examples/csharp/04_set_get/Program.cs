using System.Diagnostics; using System.IO;
var d = Path.Combine(Path.GetTempPath(), "vault_" + Guid.NewGuid());
Directory.CreateDirectory(d);
Run("init " + d, "testpassphrase123\n");
Run("unlock " + d, "testpassphrase123\n");
Run("set " + d + " mykey --value myvalue", null);
var psi = new ProcessStartInfo("b4n1-secrets", "get " + d + " mykey");
psi.RedirectStandardOutput = true; psi.UseShellExecute = false;
var p = Process.Start(psi)!; p.WaitForExit();
var v = p.StandardOutput.ReadToEnd().Trim();
Console.WriteLine("get: " + v);
if (!v.Contains("myvalue")) throw new Exception("mismatch");
Console.WriteLine("OK");
static void Run(string args, string input) {
    var psi = new ProcessStartInfo("b4n1-secrets", args);
    psi.RedirectStandardInput = true; psi.RedirectStandardOutput = true; psi.RedirectStandardError = true; psi.UseShellExecute = false;
    var p = Process.Start(psi)!;
    if (input != null) { p.StandardInput.Write(input); p.StandardInput.Close(); }
    p.WaitForExit();
}
