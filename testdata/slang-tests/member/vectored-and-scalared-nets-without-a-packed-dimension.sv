
module m;
    typedef struct {logic a; logic b;} S;
    typedef struct packed {logic [1:0] a; logic b;} P;

    wire vectored a [3:0];
    wire scalared logic b [1:0];
    wire vectored S c;

    wire vectored [3:0] d [2];
    wire scalared P e;
    wire vectored integer f;
endmodule
