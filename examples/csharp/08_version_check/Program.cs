using B4N1.Secrets;
var client = new SecretsClient();
var v = client.Version().Trim();
Console.WriteLine("binary version: " + v);
if (string.IsNullOrEmpty(v)) throw new Exception("no version");
Console.WriteLine("OK");
