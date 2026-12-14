
module m #(parameter type foo_t = int, foo_t foo = 1) ();
    if (foo) begin
        localparam type asdf = shortint, basdf = logic;
    end
endmodule

module top;
    m #(.foo_t()) m1();
endmodule
