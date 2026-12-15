
module m;
    typedef byte ba5_t[0:4];
    typedef byte ba2_t[2];
    typedef byte bd_t[];
    typedef byte bq_t[$];
    localparam ba5_t a = ba5_t'("AB");
    localparam ba2_t b = ba2_t'("ABC");
    localparam ba2_t c = ba2_t'("AB");
    localparam bd_t d = bd_t'("ABC");
    localparam bq_t e = bq_t'("ABC");
endmodule
