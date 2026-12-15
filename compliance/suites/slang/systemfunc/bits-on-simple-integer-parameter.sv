
module m;
    typedef int my_int_t;
    parameter int P = 5;
    localparam int LP = 10;
    parameter my_int_t R = 42;
    localparam a = $bits(P);
    localparam b = $bits(P+1);
    localparam c = $bits(LP);
    localparam d = $bits(R);
endmodule
