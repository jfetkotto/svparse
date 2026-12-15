
module m;
    typedef union { int a; real r; } uu_t;
    typedef union { real r; int a; } ur_t;

    function automatic string f1;
        uu_t u;
        u.r = 1.5;
        return $sformatf("%u%z", u, u);
    endfunction

    function automatic string f2;
        uu_t u;
        u.a = 65;
        return $sformatf("%u", u);
    endfunction

    localparam string s1 = f1();
    localparam string s2 = f2();

    uu_t uu;
    ur_t ur;
    initial begin
        $display("%u %z", uu, uu);
        $display("%u", ur);
    end
endmodule
