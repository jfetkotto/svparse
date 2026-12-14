
module top;
    union { union tagged { int d[]; int x; } t; int a; } u1;
    union { union tagged { chandle h; int x; } t; int a; } u2;
    union tagged { union tagged { int d[]; int x; } t; int a; } u3;
    union { union { int x; byte b; } t; int a; } u4;
endmodule
