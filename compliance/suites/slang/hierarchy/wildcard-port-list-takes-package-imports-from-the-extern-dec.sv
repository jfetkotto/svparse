
package p;
    typedef logic [3:0] t;
    localparam int K = 7;
endpackage

extern module m import p::*; #(parameter int W = K) (input t a);
module m (.*);
    localparam int L = K + W;
endmodule

module top;
    logic [3:0] x;
    m u(.a(x));
endmodule
