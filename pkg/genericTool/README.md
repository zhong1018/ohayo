### 泛型基础

切片支持的方法:

- Filter
- Map
- FlatMap
- Reduce
- ForEach
- Times
- Uniq
- UniqBy
- GroupBy
- Chunk
- PartitionBy
- Flatten
- Shuffle
- Reverse
- KeyBy
- Drop
- DropRight
- DropWhile
- DropRightWhile
- Contains
- ContainsBy
- Every
- Some
- Intersect
- Difference
- Union
- Join

map支持的方法:

- Keys
- Values
- Entries
- FromEntries
- Assign (merge of maps)
- MapValues

查询支持的函数:

- IndexOf
- LastIndexOf
- Find
- Last
- Nth
- Sample
- Samples

其他函数:

- Ternary (1 line if/else statement)  三目运算

### Map

```go
import "git.sidewalkgroup.com/RD/genericTool"

genericTool.Map[int64, string]([]int64{1, 2, 3, 4}, func (x int64, _ int) string {
return strconv.FormatInt(x, 10)
})
// []string{"1", "2", "3", "4"}
```

### FlatMap

```go
genericTool.FlatMap[int, string]([]int{0, 1, 2}, func (x int, _ int) []string {
return []string{
strconv.FormatInt(x, 10),
strconv.FormatInt(x, 10),
}
})
// []string{"0", "0", "1", "1", "2", "2"}
```

### Filter

```go
even := genericTool.Filter[int]([]int{1, 2, 3, 4}, func (x int, _ int) bool {
return x%2 == 0
})
// []int{2, 4}
```

### Contains

```go
present := genericTool.Contains[int]([]int{0, 1, 2, 3, 4, 5}, 5)
// true
```

### ContainsBy

```go
present := genericTool.ContainsBy[int]([]int{0, 1, 2, 3, 4, 5}, func (x int) bool {
return x == 3
})
// true
```

### Reduce

```go
sum := genericTool.Reduce[int, int]([]int{1, 2, 3, 4}, func (agg int, item int, _ int) int {
return agg + item
}, 0)
// 10
```

### ForEach

```go

genericTool.ForEach[string]([]string{"hello", "world"}, func (x string, _ int) {
println(x)
})

```

### Times

```go

genericTool.Times[string](3, func (i int) string {
return strconv.FormatInt(int64(i), 10)
})
// []string{"0", "1", "2"}
```

### Uniq

```go
uniqValues := genericTool.Uniq[int]([]int{1, 2, 2, 1})
// []int{1, 2}
```

### UniqBy

```go
uniqValues := genericTool.UniqBy[int, int]([]int{0, 1, 2, 3, 4, 5}, func (i int) int {
return i%3
})
// []int{0, 1, 2}
```

### GroupBy

```go

groups := genericTool.GroupBy[int, int]([]int{0, 1, 2, 3, 4, 5}, func (i int) int {
return i%3
})
// map[int][]int{0: []int{0, 3}, 1: []int{1, 4}, 2: []int{2, 5}}
```

### Chunk

```go
genericTool.Chunk[int]([]int{0, 1, 2, 3, 4, 5}, 2)
// [][]int{{0, 1}, {2, 3}, {4, 5}}

genericTool.Chunk[int]([]int{0, 1, 2, 3, 4, 5, 6}, 2)
// [][]int{{0, 1}, {2, 3}, {4, 5}, {6}}

genericTool.Chunk[int]([]int{}, 2)
// [][]int{}

genericTool.Chunk[int]([]int{0}, 2)
// [][]int{{0}}
```

### PartitionBy

```go

partitions := genericTool.PartitionBy[int, string]([]int{-2, -1, 0, 1, 2, 3, 4, 5}, func (x int) string {
if x < 0 {
return "negative"
} else if x%2 == 0 {
return "even"
}
return "odd"
})
// [][]int{{-2, -1}, {0, 2, 4}, {1, 3, 5}}
```

### Flatten

```go
flat := genericTool.Flatten[int]([][]int{{0, 1}, {2, 3, 4, 5}})
// []int{0, 1, 2, 3, 4, 5}
```

### Shuffle

```go
randomOrder := genericTool.Shuffle[int]([]int{0, 1, 2, 3, 4, 5})
//random
```

### Reverse

```go
reverseOrder := genericTool.Reverse[int]([]int{0, 1, 2, 3, 4, 5})
// []int{5, 4, 3, 2, 1, 0}
```

### KeyBy

```go
m := genericTool.KeyBy[int, string]([]string{"a", "aa", "aaa"}, func (str string) int {
return len(str)
})
// map[int]string{1: "a", 2: "aa", 3: "aaa"}

type Character struct {
dir  string
code int
}
characters := []Character{
{dir: "left", code: 97},
{dir: "right", code: 100},
}
result := genericTool.KeyBy[string, Character](characters, func (char Character) string {
return string(rune(char.code))
})
//map[a:{dir:left code:97} d:{dir:right code:100}]
```

### Drop

```go
l := genericTool.Drop[int]([]int{0, 1, 2, 3, 4, 5}, 2)
// []int{2, 3, 4, 5}
```

### DropRight

```go
l := genericTool.DropRight[int]([]int{0, 1, 2, 3, 4, 5}, 2)
// []int{0, 1, 2, 3}
```

### DropWhile

```go
l := genericTool.DropWhile[string]([]string{"a", "aa", "aaa", "aa", "aa"}, func (val string) bool {
return len(val) <= 2
})
// []string{"aaa", "aa", "aa"}
```

### DropRightWhile

```go
l := genericTool.DropRightWhile[string]([]string{"a", "aa", "aaa", "aa", "aa"}, func (val string) bool {
return len(val) <= 2
})
// []string{"a", "aa", "aaa"}
```

### Keys

```go
keys := genericTool.Keys[string, int](map[string]int{"foo": 1, "bar": 2})
// []string{"bar", "foo"}
```

### Values

```go
values := genericTool.Values[string, int](map[string]int{"foo": 1, "bar": 2})
// []int{1, 2}
```

### Entries

```go
entries := genericTool.Entries[string, int](map[string]int{"foo": 1, "bar": 2})
// []genericTool.Entry[string, int]{
//     {
//         Key: "foo",
//         Value: 1,
//     },
//     {
//         Key: "bar",
//         Value: 2,
//     },
// }
```

### FromEntries

```go
m := genericTool.FromEntries[string, int]([]genericTool.Entry[string, int]{
{
Key: "foo",
Value: 1,
},
{
Key: "bar",
Value: 2,
},
})
// map[string]int{"foo": 1, "bar": 2}
```

### Assign

```go
mergedMaps := genericTool.Assign[string, int](
map[string]int{"a": 1, "b": 2},
map[string]int{"b": 3, "c": 4},
)
// map[string]int{"a": 1, "b": 3, "c": 4}
```

### MapValues

```go
m1 := map[int]int64{1: 1, 2: 2, 3: 3}

m2 := genericTool.MapValues[int, int64, string](m, func (x int64, _ int) string {
return strconv.FormatInt(x, 10)
})
// map[int]string{1: "1", 2: "2", 3: "3"}
```

### Every

```go
ok := genericTool.Every[int]([]int{0, 1, 2, 3, 4, 5}, []int{0, 2})
// true

ok := genericTool.Every[int]([]int{0, 1, 2, 3, 4, 5}, []int{0, 6})
// false
```

### Some

```go
ok := genericTool.Some[int]([]int{0, 1, 2, 3, 4, 5}, []int{0, 2})
// true

ok := genericTool.Some[int]([]int{0, 1, 2, 3, 4, 5}, []int{-1, 6})
// false
```

### Intersect

```go
result1 := genericTool.Intersect[int]([]int{0, 1, 2, 3, 4, 5}, []int{0, 2})
// []int{0, 2}

result2 := genericTool.Intersect[int]([]int{0, 1, 2, 3, 4, 5}, []int{0, 6}
// []int{0}

result3 := genericTool.Intersect[int]([]int{0, 1, 2, 3, 4, 5}, []int{-1, 6})
// []int{}
```

### Difference

```go
left, right := genericTool.Difference[int]([]int{0, 1, 2, 3, 4, 5}, []int{0, 2, 6})
// []int{1, 3, 4, 5}, []int{6}

left, right := Difference[int]([]int{0, 1, 2, 3, 4, 5}, []int{0, 1, 2, 3, 4, 5})
// []int{}, []int{}
```

### Join

```
union := genericTool.Join[int]([]int{0, 1, 2}, []int{3,4})
// []int{0, 1, 2, 3, 4}
```

### Union

```go
union := genericTool.Union[int]([]int{0, 1, 2, 3, 4, 5}, []int{0, 2, 10})
// []int{0, 1, 2, 3, 4, 5, 10}
```

### IndexOf

```go
found := genericTool.IndexOf[int]([]int{0, 1, 2, 1, 2, 3}, 2)
// 2

notFound := genericTool.IndexOf[int]([]int{0, 1, 2, 1, 2, 3}, 6)
// -1
```

### LastIndex

```go
found := genericTool.LastIndexOf[int]([]int{0, 1, 2, 1, 2, 3}, 2)
// 4

notFound := genericTool.LastIndexOf[int]([]int{0, 1, 2, 1, 2, 3}, 6)
// -1
```

### Find

```go
str, ok := genericTool.Find[string]([]string{"a", "b", "c", "d"}, func (i string) bool {
return i == "b"
})
// "b", true

str, ok := genericTool.Find[string]([]string{"foobar"}, func (i string) bool {
return i == "b"
})
// "", false
```

### Last

```go
last, err := genericTool.Last[int]([]int{1, 2, 3})
// 3
```

### Nth

```go
//返回切片中索引n处的元素。如果n为负数，则返回从末尾开始的第n个元素。当n超出切片边界时返回错误
nth, err := genericTool.Nth[int]([]int{0, 1, 2, 3}, 2)
// 2

nth, err := genericTool.Nth[int]([]int{0, 1, 2, 3}, -2)
// 2
```

### Sample

```go
//取随机1个元素
genericTool.Sample[string]([]string{"a", "b", "c"})

genericTool.Sample[string]([]string{})
// ""
```

### Samples

```go
//取随机元素N个元素
genericTool.Samples[string]([]string{"a", "b", "c"}, 3)
// []string{"a", "b", "c"} in random order
```

### Ternary

```go
result := genericTool.Ternary[string](true, "a", "b")
// "a"

result := genericTool.Ternary[string](false, "a", "b")
// "b"
```

