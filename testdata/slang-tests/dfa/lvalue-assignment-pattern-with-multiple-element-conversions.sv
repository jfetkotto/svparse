
module m;
    typedef enum { A, B } e_t;
    function automatic void foo;
        logic [4:0] data[2];
        e_t [4:0] a;
        logic b, c, d, e, f;
        '{ a, '{ b, c, d, e, f } } = data;
    endfunction
endmodule
