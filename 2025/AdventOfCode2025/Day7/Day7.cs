using AdventOfCode2025.Services;
using System.Diagnostics;
using System.Reflection.Metadata;
using System.Text.RegularExpressions;

namespace AdventOfCode2025.Day7
{
    public class Day7 : IDay<int>
    {
        private readonly IReaderService _reader;

        private const char _start = 'S';
        private const char _splitter = '^';
        private const char _emptySpace = '.';

        private const char _left = 'L';
        private const char _right = 'R';

        public Day7(IReaderService reader)
        {
            _reader = reader;
        }

        public int SolvePart1(string inputPath)
        {
            var input = _reader.ReadLinesAsStrings(inputPath);

            var beamPositions = new HashSet<int>();
            var splits = 0;

            for (var i = 0; i < input.Length; i++)
            {
                var line = input[i];

                if (i == 0)
                {
                    var start = line.IndexOf(_start);
                    Debug.Assert(start != -1);

                    beamPositions.Add(start);

                    continue;
                }

                var (newBeamPositions, newSplits) = GetUpdatedBeamPositions(beamPositions, line);

                beamPositions = newBeamPositions;
                splits += newSplits;
            }

            return splits;
        }

        public int SolvePart2(string inputPath)
        {
            var input = _reader.ReadLinesAsStrings(inputPath);


            var pathsVisited = 0;

            var beamPath = new Stack<char>();
            
            for (var i = 0; i < input.Length; i++)
            {
                var line = input[i];

                if (i == 0)
                {
                    var start = line.IndexOf(_start);
                    Debug.Assert(start != -1);

                    continue;
                }

                
            }

        }

        private (HashSet<int> beamPositions, int splits) GetUpdatedBeamPositions(HashSet<int> beamPositions, string line)
        {
            Debug.Assert(beamPositions.Count != 0);

            var newBeamPositions = new HashSet<int>();
            var splits = 0;

            foreach (var beamPosition in beamPositions)
            {

                switch (line[beamPosition])
                {
                    case _emptySpace:
                        newBeamPositions.Add(beamPosition);
                        break;
                    case _splitter:
                        Debug.Assert(beamPosition != 0 || beamPosition == line.Length - 1); // Assume splitters are never at the edges
                        newBeamPositions.Add(beamPosition - 1);
                        newBeamPositions.Add(beamPosition + 1);
                        splits++;
                        break;
                    default:
                        throw new Exception("Unsupported character");
                }
            }

            return (newBeamPositions, splits);
        }
    }
}
