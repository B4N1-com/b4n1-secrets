using System.Diagnostics; using System.IO;
var d = Path.Combine(Path.GetTempPath(), "vault_" + Guid.NewGuid());
Directory.CreateDirectory(d);
Run("init " + d, "testpassphrase123\n");
Run("unlock " + d, "testpassphrase123\n");
Run("set " + d + " key1 --value val1", null);
var psi = new ProcessStartInfo("b4n1-secrets", "list " + d);
psi.RedirectStandardOutput = true; psi.UseShellExecute = false;
var p = Process.Start(psi)!; p.WaitForExit();
var l = p.StandardOutput.ReadToEnd().Trim();
Console.WriteLine("list: " + l);
if (l.Length == 0) throw new Exception("empty");
Console.WriteLine("OK");
static void Run(string args, string input) {
    var psi = new ProcessStartInfo("b4n1-secrets", args);
    psi.RedirectStandardInput = true; psi.RedirectStandardOutput = true; psi.RedirectStandardError = true; psi.UseShellExecute = false;
    var p = Process.Start(psi)!;
    if (input != null) { p.StandardInput.Write(input); p.StandardInput.Close(); }
    p.WaitForExit();
}
