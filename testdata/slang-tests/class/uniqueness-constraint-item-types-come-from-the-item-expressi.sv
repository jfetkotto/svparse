
class C;
    rand bit [31:0] a;
    rand bit [3:0] b;
    rand int arr[4];
    rand int q[$];
    constraint c1 { unique {a[3:0], b, a[7:4]}; }
    constraint c2 { unique {arr, arr[1], q[2], q}; }
    constraint c3 { unique {a[3:0], a[7:0]}; }
endclass
