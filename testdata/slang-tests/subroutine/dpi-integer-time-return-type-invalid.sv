
module m;
    import "DPI-C" function integer f1();
    import "DPI-C" function time f2();

    // Enums are small values if their base type is [H.7.3].
    typedef enum {A, B} e_int;
    typedef enum bit {C, D} e_bit;
    typedef enum integer {E, F} e_integer;
    typedef enum bit [7:0] {G, H} e_byte;
    import "DPI-C" function e_int f3();
    import "DPI-C" function e_bit f4();
    import "DPI-C" function e_integer f5();
    import "DPI-C" function e_byte f6();
endmodule
