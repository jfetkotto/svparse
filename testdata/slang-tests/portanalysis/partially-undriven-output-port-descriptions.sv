
typedef struct packed { logic a; logic [1:0] b; logic c; } s_t;
typedef struct packed { struct packed { logic a; logic [1:0] b; } in; logic [3:0] c; } ns_t;
typedef struct { logic a; logic [1:0] b; } us_t;
typedef struct { logic [3:0] arr [2]; int x; } ua_t;
typedef struct { real r; logic [3:0] v; } ur_t;
typedef enum logic [3:0] { A, B } e_t;
typedef enum logic [0:3] { C, D } ea_t;
typedef union packed { logic [7:0] a; logic [7:0] b; } pu_t;
typedef union { logic [7:0] a; logic [3:0] b; } uu_t;

module m(
    output logic [7:0] v1,
    output logic [7:4] v2,
    output logic [1:4] v3,
    output logic [7:0] v4,
    output logic [0:7] v5,
    output logic [3:0] u1 [2:5],
    output logic [3:0] u2 [5:2],
    output logic c1 [8],
    output logic [3:0][1:0] p1,
    output logic [0:3][1:0] p2,
    output logic [3:0][3:0] p3,
    output logic [1:4][1:0] p4,
    output logic [1:0] u3 [3:0][0:1],
    output logic [7:0] m1 [2],
    output logic [7:0] q [2],
    output logic [7:0] r [1:0],
    output s_t s,
    output ns_t ns,
    output us_t us,
    output ua_t ua,
    output ur_t ur,
    output s_t sa [2],
    output s_t [1:0] ps,
    output byte by,
    output integer ig,
    output int i2,
    output e_t en,
    output ea_t ea,
    output pu_t pu,
    output uu_t uu,
    output logic big [0:1048575],
    output logic one,
    output logic [3:0] full
);
    assign v1[3:0] = 0;
    assign v2[5:4] = 0;
    assign v3[1:2] = 0;
    assign v4[0] = 0; assign v4[4:3] = 0;
    assign v5[1] = 0; assign v5[4:5] = 0;
    assign u1[3] = 0; assign u1[4][1:0] = 0;
    assign u2[3] = 0; assign u2[4][1:0] = 0;
    assign c1[3] = 0;
    assign p1[3] = 0; assign p1[1][0] = 0;
    assign p2[0] = 0; assign p2[2][1] = 0;
    assign p3[0][1:0] = 0;
    assign p4[1][0] = 0; assign p4[3] = 0; assign p4[4][1] = 0;
    assign u3[3][0] = 0; assign u3[2][1][1] = 0; assign u3[0] = '{default:0};
    assign m1[0][2] = 0; assign m1[0][5] = 0; assign m1[1] = 0;
    assign q[0][5:0] = 0; assign q[1][3:2] = 0; assign q[1][7:6] = 0;
    assign r[1][5:0] = 0; assign r[0][3:2] = 0; assign r[0][7:6] = 0;
    assign s.a = 1; assign s.b[1] = 1;
    assign ns.in.b[1] = 0; assign ns.c[3:2] = 0;
    assign us.a = 1;
    assign ua.arr[1] = 0; assign ua.x[7:0] = 0;
    assign ur.v = 0;
    assign sa[0] = 0; assign sa[1].a = 0;
    assign ps[0] = 0; assign ps[1].c = 0;
    assign by[3:0] = 0;
    assign ig[31:1] = 0;
    assign i2[0] = 0; assign i2[8] = 0; assign i2[31:16] = 0;
    assign en[1:0] = 0;
    assign ea[0] = 0; assign ea[2] = 0;
    assign pu.a[3:0] = 0;
    assign uu.b = 0;
    assign big[5] = 0;
    assign one = 0;
    assign full[1:0] = 0; assign full[3:2] = 0;
endmodule
