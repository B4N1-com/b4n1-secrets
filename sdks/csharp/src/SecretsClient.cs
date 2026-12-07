using System;
using System.Diagnostics;
using System.IO;

namespace B4N1.Secrets
{
    public class SecretsClient
    {
        private readonly string _binary;
        public SecretsClient(string binaryPath = null)
        {
            _binary = binaryPath ?? GetBinaryPath();
        }
        public static string GetBinaryPath()
        {
            var env = Environment.GetEnvironmentVariable("B4N1SECRETS_BIN_PATH");
            if (env != null) return env;
            var dir = Path.Combine(AppContext.BaseDirectory, "native");
            var arch = System.Runtime.InteropServices.RuntimeInformation.ProcessArchitecture.ToString();
            string name;
            if (System.Runtime.InteropServices.RuntimeInformation.IsOSPlatform(System.Runtime.InteropServices.OSPlatform.Windows))
                name = "b4n1secrets-windows-amd64.exe";
            else if (System.Runtime.InteropServices.RuntimeInformation.IsOSPlatform(System.Runtime.InteropServices.OSPlatform.OSX))
                name = arch == "Arm64" ? "b4n1secrets-macos-arm64" : "b4n1secrets-macos-x64";
            else
                name = arch == "Arm64" ? "b4n1secrets-linux-arm64" : "b4n1secrets-linux-amd64";
            var bundled = Path.Combine(dir, name);
            if (File.Exists(bundled)) return bundled;
            return "b4n1secrets";
        }
        private string Run(params string[] args)
        {
            var psi = new ProcessStartInfo(_binary);
            psi.Arguments = string.Join(" ", args);
            psi.RedirectStandardOutput = true;
            psi.RedirectStandardError = true;
            psi.UseShellExecute = false;
            var p = Process.Start(psi);
            p.WaitForExit();
            string result = p.StandardOutput.ReadToEnd().Trim();
            p.Dispose();
            return result;
        }
        public string Version() => Run("--version");
        public string List(string dir, bool meta = false) => meta ? Run("list", dir, "--meta") : Run("list", dir);
        public string Get(string dir, string key) => Run("get", dir, key);
        public string Close(string dir) => Run("close", dir);
    }
}