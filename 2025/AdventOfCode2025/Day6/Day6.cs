using AdventOfCode2025.Services;
using System.Diagnostics;
using System.Reflection.Metadata;
using System.Text.RegularExpressions;

namespace AdventOfCode2025.Day6
{
    public class Day6 : IDay<ulong>
    {
        private readonly IReaderService _reader;

        private static readonly char[] _operators = ['*', '+'];

        public Day6(IReaderService reader)
        {
            _reader = reader;
        }

        public ulong SolvePart1(string inputPath)
        {
            var input = _reader
                .ReadLinesAsStrings(inputPath)
                .Select(l => Regex.Matches(l, "[*+\\d]+").Select(m => m.Value));

            var operands = input
                .Take(input.Count() - 1)
                .Select(line =>
                {
                    var ints = ToInts(line);
                    return ints.ToArray();
                })
                .ToArray();


            var operators = input.Last().ToArray();

            return operators
                .Select((op, i) => (value: op, index: i))
                .Select(element =>
                {
                    var function = GetOperatorFunction(element.value);

                    return operands
                        .Select(line => (ulong)line[element.index])
                        .Aggregate(function);
                })
                .Aggregate((ulong)0, (sum, current) => sum + current);
        }

        public ulong SolvePart2(string inputPath)
        {
            var input = _reader
                .ReadLinesAsStrings(inputPath);

            var operandsLines = input.Take(input.Count() - 1);
            var operators = input.Last();

            ulong sum = 0;

            for (var i = 0; i < operators.Length; i++)
            {
                if (operators[i] == ' ')
                {
                    continue;
                }

                var nextOperatorIndex = operators.IndexOfAny(_operators, i + 1);

                var problemLastIndex = nextOperatorIndex == -1 ? operators.Length - 1 : nextOperatorIndex - 2;

                var problemOperandsLines = operandsLines.Select(line => line[i..(problemLastIndex + 1)]);
                var problemOperands = GetCephalopodOperands(problemOperandsLines);
                var problemFunction = GetOperatorFunction(operators[i].ToString());

                var solution = problemOperands
                    .Select(operand => (ulong)operand)
                    .Aggregate(problemFunction);

                sum += solution;
            }

            return sum;
        }

        private IEnumerable<int> ToInts(IEnumerable<string> ints)
            => ints.Select(int.Parse);

        private Func<ulong, ulong, ulong> GetOperatorFunction(string op)
            => op switch
            {
                "*" => (a, b) => a * b,
                "+" => (a, b) => a + b,
                _ => throw new ArgumentException()
            };

        private IEnumerable<int> GetCephalopodOperands(IEnumerable<string> operandLines)
        {
            var operands = new List<int>();
            var stringLength = operandLines.First().Length;

            Debug.Assert(operandLines.All(l => l.Length == stringLength));

            for (var i = stringLength - 1; i >= 0; i--)
            {
                var digits = new List<int>();

                for (var j = 0; j < operandLines.Count(); j++)
                {
                    var value = operandLines.ElementAt(j)[i];

                    if (value != ' ')
                    {
                        digits.Add((int)char.GetNumericValue(value));
                    }
                }

                operands.Add(JoinToInt(digits));
            }

            return operands;
        }

        private int JoinToInt(IEnumerable<int> ints)
            => ints
                .Reverse()
                .Select((value, index) => (value, index))
                .Aggregate(0, (sum, currentElement) => sum + currentElement.value * (int)Math.Pow(10, currentElement.index));

    }
}
