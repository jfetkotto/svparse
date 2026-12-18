
module m;
    struct packed { logic a; int b; } ps;

    struct packed signed { logic [3:0] x; logic y; } sps;

    union packed { logic [7:0] u8; logic [3:0][1:0] pair; } pu;

    struct { int i; real r; } us;

    union { int i; real r; } uu;

    typedef struct packed { logic b; } my_t;
    my_t named;

    struct { struct { int x; int y; } inner; int z; } nested;

    struct {
        int f0[]; int f1[$]; int f2[*]; int f3[int]; int f4[4];
        int f5; int f6; int f7; int f8; int f9;
    } wide;

    enum logic [1:0] { FOO, BAR, BAZ } ue;

    typedef enum { X, Y } my_enum_t;
    my_enum_t named_enum;

    enum { E0, E1, E2, E3, E4, E5, E6, E7, E8, E9, E10, E11, E12, E13, E14, E15 } wide_enum;
endmodule
