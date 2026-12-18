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
        /// <summary>
        /// Ruta del motor: sale de B4N1_&lt;CRATE&gt;_BIN (o su alias de ruta) o del
        /// asset del release, verificado y cacheado. Sin bin/ empotrado ni PATH.
        /// </summary>
        public static string GetBinaryPath()
        {
            return Resolver.Resolve();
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