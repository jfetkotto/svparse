
module m;
    typedef struct { int x; byte y; } us_t;
    typedef union { int x; real r; } uu_t;
    typedef struct { int x; uu_t u; byte b[2]; } nest_t;
    typedef struct { int x; real r; } bs_t;
    typedef union { real r; int x; } bu_t;
    us_t us; uu_t uu; nest_t n; bs_t bs; bu_t bu;
    integer fd, c;
    initial begin
        c = $fread(us, fd);
        c = $fread(uu, fd);
        c = $fread(n, fd);
        c = $fread(bs, fd);
        c = $fread(bu, fd);
    end
endmodule
