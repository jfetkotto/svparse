
module top;
    logic a, b;
    cover property (a |-> b);
    cover property (if (a) b);
    cover property (if (a) b else b);
    cover property (case (a) 0: b; 1: b; endcase);
    cover property (case (a) 0: b; 1: b; default: b; endcase);
    cover property (case (a) 0: b; 1: a |-> b; default: b; endcase);
    cover property (not (a |=> b));
    cover property (nexttime a);
endmodule
