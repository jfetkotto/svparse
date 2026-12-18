
class Obj; endclass
typedef struct { int a; } S;

class C;
    real A[2];
    rand Obj O[2];
    rand int x;
    constraint c1 { foreach (A[i,j]) x > j; }
    constraint c2 { foreach (O[i,j]) x > j; }
endclass

module top;
    real r[2];
    S s[2];
    int I[2];
    bit [3:0] V[2][3];
    int Q[$];
    initial begin
        foreach (r[i,j]) begin end
        foreach (s[i,j]) begin end
        foreach (r[i]) begin end
        foreach (I[i,j]) begin end
        foreach (V[i,j,k]) begin end
        foreach (Q[i,j]) begin end
    end
endmodule
