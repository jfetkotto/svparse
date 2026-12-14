
class B #(type T = int); endclass

module m;
    // Generate block condition
    if ($bits(enum {GA, GB}) == 32) begin : g int y; end
    localparam int x1 = GB;

    // Class extends clause
    class C extends B #(enum {CA, CB});
        int x;
    endclass
    localparam int x2 = CB;

    initial begin
        int z;

        // Statement expressions, with and without nested blocks
        z = $bits(enum {SA, SB});
        z = SA;
        if ($bits(enum {TA, TB}) == 32) begin int y; end
        z = TB;

        // Randsequence productions with ports and code blocks
        randsequence(main)
            main : first second third;
            enum {PA, PB} first(int x = 1) : { return PA; };
            enum {QA, QB} second : { int y; y = 1; return QA; };
            third : { int k = PB; int l = QB; };
        endsequence
    end
endmodule
