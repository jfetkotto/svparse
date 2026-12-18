
module m;
    typedef enum { A, B } e_t;
    e_t e;
    initial begin
        e = e.first(1);
        e = e.last(1);
        e = e.next(1, 2);
        e = e.prev(1, 2);
    end
    int k;
    initial k = e.num(1);
endmodule
