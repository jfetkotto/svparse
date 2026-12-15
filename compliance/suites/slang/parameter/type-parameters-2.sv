
package p;
localparam type x_t = logic[3:0];
localparam type y_t = logic[3:0];
endpackage
module m #(parameter type foo_t, foo_t foo = 1) ();
    if (foo) begin
        localparam type asdf = shortint, basdf = logic;
    end
endmodule

module top;
    m #(longint) m1();
endmodule
