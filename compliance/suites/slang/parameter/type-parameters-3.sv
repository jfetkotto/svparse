
module m #(parameter type foo_t, foo_t foo = 1) ();
    if (foo) begin
        localparam type asdf = shortint, basdf = logic;
    end
endmodule

module top;
    typedef struct packed { logic l; } asdf;
    m #(.foo_t(asdf)) m1();
endmodule
