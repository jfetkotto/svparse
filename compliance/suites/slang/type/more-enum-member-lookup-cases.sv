
module m #(parameter enum {Q,R} p1 = Q, int p2 = $bits(enum{S,T}));
    initial randsequence () enum {A,B} foo : { int i = A; }; endsequence
    initial for (enum {A,B} f = A; f != B; f = B) begin automatic int i = B; end
    localparam int q = $bits(enum{A,B}) + $bits(enum{C,D});
    localparam r = B;
    localparam type s = type(B);
    localparam t = R;
    localparam u = T;
endmodule

module n #(type T = enum {U,V}, parameter p = U)(input enum {A,B} i = A,
            output int o = $bits(enum {C,D}), q = C);
    int a[] = '{U, A, C};
endmodule

checker c (enum {A,B} test_sig = A);
    a1: assert property (B);
endchecker

property p(enum {A,B} a = A);
    B;
endproperty

module o;
    int i,j;
    initial i = $bits(enum{A,B});
    assign j = $bits(enum{C,D});

    localparam p = A;
    localparam q = C;
endmodule
