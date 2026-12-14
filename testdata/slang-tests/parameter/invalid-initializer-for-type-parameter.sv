
module m #(parameter type T = int) ();
endmodule

module top;
    m #(.T(1 + 1)) i();
endmodule
