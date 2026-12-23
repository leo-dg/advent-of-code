using AdventOfCode2026.Solvers;

if (args.Length != 2)
{
    throw new Exception("Invalid arguments");
}

var selectedDay = int.Parse(args[0]);
var selectedPart = int.Parse(args[1]);

var solver = Solvers.Days[selectedDay - 1];
var input = File
    .ReadAllText($"Inputs/day-{selectedDay}.txt")
    .Trim();

if (selectedPart == 2)
{
    Console.WriteLine(solver.SolveDay2(input));
}
else
{
    Console.WriteLine(solver.SolveDay1(input));
}