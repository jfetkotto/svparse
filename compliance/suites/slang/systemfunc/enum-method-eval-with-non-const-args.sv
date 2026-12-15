
module m;
    typedef enum { A, B } e_t;
    e_t e;
    localparam e_t nxt = e.next;
    localparam string nm = e.name;
    localparam e_t ce = A;
    int n;
    localparam e_t nxt2 = ce.next(n);
endmodule
