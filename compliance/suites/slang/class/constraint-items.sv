
class A;
    int i;
    rand A a;
    constraint c {
        i == 1;
        i inside {-4, 5, [3:8]};
        i >= 0 && i < 9;

        i == 'x;
        i == 3'bx;
        real'(i) == 3.1;
        3.1 == real'(i);
        a == null;
        i === 3;
    }
endclass

class B;
    rand integer x, y, z;
    constraint c1 {x inside {3, 5, [9:15], [24:32], [y:2*y], z};}

    rand integer a, b, c;
    constraint c2 {a inside {b, c};}

    integer fives[4] = '{ 5, 10, 15, 20 };
    rand integer v;
    constraint c3 { v inside {fives}; }

    constraint c4 { (a == 0) -> (b == 1); }
    constraint c5 { (a == 0) -> { b == 1; b + c == 3; } }
endclass

class C;
    rand bit [7:0] A[] ;
    constraint c1 { A.size == 5; }
    constraint c2 { A.sum() with (int'(item)) < 1000; }

    enum { big, little } mode;
    int len;
    constraint c3 {
        if (mode != big)
            if (mode == little)
                len < 10;
            else // the else applies to preceding if
                len > 100;
    }

    rand int x;
    randc int y;
    int z;
    constraint c4 {
        x dist { [100:102] :/ 1, 200 := 2, 300 := 5 };
        z + y dist { 1, 2, 3:=100 };
    }

    rand byte a[5];
    rand byte b;
    rand byte excluded;
    constraint c5 {
        unique {b, a[2:3], excluded};
        unique {a[0] + b, y, z};
        unique {a[0], x};
    }

    rand bit [7:0] arr[] ;
    constraint c6 { arr.size == 5; }
    constraint c7 { arr.sum() with (int'(item)) < 1000; }

    task t; endtask
    function void f(ref int x); endfunction

    constraint c8 { t(); f(x); }

    constraint c9 {
        disable soft x; soft x dist {5, 8};
        disable soft z;
        solve a, b, x before excluded, A;
        solve 3 before y;
        x -> { solve a before b; }
    }
endclass

class D;
    int A [2][3][4];
    bit [3:0][2:1] B [5:1][4];
    constraint c1 {
        foreach (A[i, j, k]) A[i][j][k] inside {2,4,8,16};
        foreach (B[q, r, , s]) 32'(B[q][r]) inside {1,2,3};
    }

    randc int b;
    constraint c2 {
        soft b > 4;
    }
endclass
