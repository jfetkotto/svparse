
module top;
    typedef union tagged { int A; void B; } u_t;

    function automatic int f(u_t u);
        return u matches tagged A .v &&& v > 2 ? (u matches tagged A .w ? v + w : 1) : 2;
    endfunction

    localparam int X = f(tagged A 5);
    localparam int Y = f(tagged A 1);
    localparam int Z = f(tagged B);
endmodule
