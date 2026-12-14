
class C;
    rand int unsigned a;
    constraint test_c {
        a dist {
            1      :/ 9
            [2:10] :/ 1
        };
    }
endclass
