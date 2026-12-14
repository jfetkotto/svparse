
module top;
    function automatic string f1();
        int aa[int];
        return $sformatf("%p|%0p", aa, aa);
    endfunction

    typedef union {int i; byte b;} u_t;
    function automatic u_t mkb(); u_t u; u.b = 8'd7; return u; endfunction
    function automatic u_t mki(); u_t u; u.i = 9; return u; endfunction

    localparam string s1 = f1();
    localparam u_t ub = mkb();
    localparam u_t ui = mki();
    localparam string s2 = $sformatf("%p", ub);
    localparam string s3 = $sformatf("%p|%0p", ui, ui);
endmodule
