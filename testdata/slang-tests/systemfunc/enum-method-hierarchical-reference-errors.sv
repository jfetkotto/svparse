
typedef enum { A, B } e_t;
module m;
    localparam e_t f = n_ev.ev.first;
    localparam int cnt = n_ev.ev.num;
endmodule
module n_ev;
    e_t ev;
endmodule
