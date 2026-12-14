
typedef struct packed { logic [3:0] a; logic [3:0] b; } S;
typedef union tagged { void Invalid; int Valid; } U;

module top;
    int arr[3];
    U u;

    sub1 s1(.p('{a: n1, b: 2}));
    sub2 s2(.p(arr.sum(x) with (x * 2)), .q(n2));
    sub2 s3(.p(arr.sum() with (item)), .q(item));
    sub2 s4(.p(u matches tagged Valid .v &&& v > 0 ? v : n3), .q());
endmodule

module sub1(input S p); endmodule
module sub2(input integer p, input logic q); endmodule
