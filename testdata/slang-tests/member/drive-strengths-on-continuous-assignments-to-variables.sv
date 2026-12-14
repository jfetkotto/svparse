
module m;
    logic e;
    logic v1, v2, v3;
    wire w;
    struct packed { logic a; logic b; } sv;
    assign (strong1, pull0) v1 = e;
    assign (strong1, pull0) #1 v2 = e;
    assign (weak0, weak1) {w, sv.a} = 2'b11;
    assign (strong1, pull0) w = e;
    assign v3 = e;
endmodule
