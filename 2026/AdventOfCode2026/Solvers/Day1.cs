namespace AdventOfCode2026.Solvers
{
    public class Day1 : ISolver
    {
        public object SolveDay1(string input)
            => GetAggregatedIdCounts(input);

        public object SolveDay2(string input)
            => GetAggregatedIdCounts(input, false);

        private static int GetAggregatedIdCounts(string input, bool descending = true) 
            => input
                .Split(Environment.NewLine)
                .GroupBy(id => id)
                .Select(group => (id: int.Parse(group.Key), count: group.Count()))
                .OrderBy(grouping => descending ? -grouping.count : grouping.count)
                .Take(3)
                .Aggregate(1, (result, grouping) => result * grouping.id);
    }
}