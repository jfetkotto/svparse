
module m;
    typedef logic signed [31:0] ls32_t;
    typedef int int_t;
    logic c;

    always_comb begin
        c = type(int) == type(int_t);

        // These don't warn.
        c = type(int) == type(ls32_t);
        c = type(int) != type(real);
    end
endmodule
