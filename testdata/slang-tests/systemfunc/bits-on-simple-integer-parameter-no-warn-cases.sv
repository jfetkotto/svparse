
module m #(parameter type T = int, parameter T TP = 5);
    typedef struct packed { logic [7:0] a; logic [7:0] b; } my_t;
    parameter my_t S = '{default: 0};

    // Allow type parameters that happen to be ints
    localparam a = $bits(T);
    localparam b = $bits(S);
    // It will warn in this case, but $bits(T) can be used instead.
    // localparam c = $bits(TP);
    localparam d = $bits(int);

    // Allow signals that are ints
    int x;
    logic [31:0] y;
    byte z;
    localparam e = $bits(x);
    localparam f = $bits(y);
    localparam g = $bits(z);
endmodule
