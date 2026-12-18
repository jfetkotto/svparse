
class C;
    rand int A[2][3];
    rand int B[2][3][4];
    rand int D[3];
    rand int x;
    constraint c1 { foreach (A[i,i]) x > i; }
    constraint c2 { foreach (B[i,,i]) x > i; }
    constraint c3 { foreach (A[i,j]) x > i + j; }
    constraint c4 { foreach (A[i]) { foreach (D[i]) x > i; } }
endclass

module top;
    C c;
endmodule
