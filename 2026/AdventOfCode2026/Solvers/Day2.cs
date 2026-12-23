using System.Drawing;
using System.Dynamic;
using System.Text;

namespace AdventOfCode2026.Solvers
{
    public class Day2 : ISolver
    {                                             // 0    1    2    3    4    5
        private static readonly char[] Waypoints = ['r', 'o', 'y', 'g', 'b', 'v'];

        public object SolveDay1(string input)
        {
            var currentPosition = 0;
            var totalDistance = 0;

            foreach (var point in input.ToCharArray())
            {
                var nextPosition = Waypoints.IndexOf(point);
 
                totalDistance += GetDistance(currentPosition, nextPosition);
                currentPosition = nextPosition;
            }

            return totalDistance;
        }

        public object SolveDay2(string input)
        {
            var pointCounts = input
                .GroupBy(point => point)
                .ToDictionary(pointGroup => pointGroup.Key, pointGroup => pointGroup.Count());

            var candidatePoints = pointCounts.Keys.ToHashSet();

            var currentPosition = 0;
            var optimisedPoints = new List<char>();

            while (candidatePoints.Count != 0)
            {
                var nextFurthestPoint = candidatePoints
                    .OrderByDescending(point => GetDistance(currentPosition, Waypoints.IndexOf(point)))
                    .First();

                candidatePoints.Remove(nextFurthestPoint);
                optimisedPoints.Add(nextFurthestPoint);
                currentPosition = Waypoints.IndexOf(nextFurthestPoint);
            }

            var optimisedProgram = CompilePoints(optimisedPoints, pointCounts);

            return SolveDay1(optimisedProgram);
        }

        private static int GetDistance(int currentPosition, int nextPosition)
            => nextPosition <= currentPosition
                    ? Waypoints.Length - currentPosition + nextPosition
                    : nextPosition - currentPosition;

        private static string CompilePoints(IEnumerable<char> points, IDictionary<char, int> pointCounts)
        {
            var builder = new StringBuilder();

            foreach (var point in points)
            {
                builder.Append(point, pointCounts[point]);
            }

            return builder.ToString();
        }
    }
}