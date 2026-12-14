
class C;
    typedef struct packed { bit [3:0] hi; bit [3:0] lo; } w_t;
    typedef union packed { bit [31:0] raw; } d_t;
    typedef struct packed { int first; bit [3:0][1:0] ids; } p_t;
    typedef struct { rand w_t p; } u_t;
    rand w_t word;
    rand d_t data;
    rand p_t pd;
    rand u_t u;
    randc w_t rc;
    rand int x;
    constraint c1 { solve word[7:4] before x; solve word.hi before x; }
    constraint c2 { soft word.lo == 1; disable soft word.lo; }
    constraint c3 { unique {data.raw[31:16], data.raw[15:0]}; }
    constraint c4 { solve pd.first before x; unique {pd.ids[0], pd.ids[1]}; }
    constraint c5 { solve u.p.hi before x; disable soft u.p.lo; }
    constraint c6 { soft rc.lo == 1; }
endclass
