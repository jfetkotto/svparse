
class C;
    localparam int P = 1;
    rand int a;
    int s1 = 5;
    int arr[2];
    byte b;
    constraint c1 { unique {a, s1, arr}; }
    constraint c2 { unique {a, P}; }
    constraint c3 { unique {a, b}; }
endclass
