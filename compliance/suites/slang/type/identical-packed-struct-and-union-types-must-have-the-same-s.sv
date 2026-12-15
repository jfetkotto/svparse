
module top;
    typedef struct packed signed { logic [3:0] a; } s1_t;
    typedef struct packed { logic [3:0] a; } s2_t;
    typedef struct packed signed { logic [3:0] a; } s3_t;
    typedef union packed signed { logic [3:0] a; } u1_t;
    typedef union packed { logic [3:0] a; } u2_t;
endmodule
