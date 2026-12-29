using System.Diagnostics;
var psi = new ProcessStartInfo("b4n1-secrets", "--help");
psi.RedirectStandardOutput = true; psi.RedirectStandardError = true; psi.UseShellExecute = false;
var p = Process.Start(psi)!; p.WaitForExit();
var h = p.StandardOutput.ReadToEnd();
Console.WriteLine("help length: " + h.Length);
if (h.Length == 0) throw new Exception("no help");
Console.WriteLine("OK");
