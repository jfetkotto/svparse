
class C; endclass

module top;
    union { C c; int a; } u1;
    union { struct { C c; } s; int a; } u2;
    union { string s; int a; } u3;
    union tagged { C c; string s; int a; } u4;
endmodule
