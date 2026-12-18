
module m #(parameter type t = struct packed { logic l; })(input t t1);
endmodule

module top;
    struct packed { logic signed l; } t;
    m m1(t);
endmodule
