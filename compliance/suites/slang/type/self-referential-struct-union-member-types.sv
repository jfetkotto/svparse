
module m;
    struct packed { int a; logic [$bits(a)-1:0] b; logic [$bits(a)-1:0] b; } s1;
    union packed { logic [3:0] a; logic [3:0] b[$bits(a)];logic [$bits(a)-1:0] b; } u1;

    struct { int a; logic [$bits(a)-1:0] b; logic [$bits(a)-1:0] b; } s2;
    union { int a; logic [$bits(a)-1:0] b; logic [$bits(a)-1:0] b; } u2;
endmodule
