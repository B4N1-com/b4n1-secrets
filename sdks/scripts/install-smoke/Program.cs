using B4N1.Secrets;

var version = new SecretsClient().Version();
if (string.IsNullOrWhiteSpace(version))
{
    throw new System.Exception("the installed engine answered an empty version");
}
System.Console.WriteLine("ok");
