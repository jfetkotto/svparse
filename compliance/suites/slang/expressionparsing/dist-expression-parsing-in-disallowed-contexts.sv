
class C;
    rand bit a;
    rand bit [3:0] b;
    constraint cmd_c {
        a  ->  b dist { 0 := 1, [1:15] := 1};
        a  -> (b dist { 0 := 1, [1:15] := 1});
    }

    int i = 1 + a dist {0 := 1, [1:15] := 1};
endclass
