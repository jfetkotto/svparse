
module m;
    typedef struct packed { logic a; logic [1:0] b; } ps_t;
    wire ps_t s;
    wire c;
    wire [1:0] e;
    logic v;
    alias c = s.a;
    alias e = s.b;
    alias s.a = v;
    alias s.b = s.b;
endmodule
