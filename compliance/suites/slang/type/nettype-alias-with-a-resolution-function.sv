
module m;
    function automatic logic res(input logic d[]);
        return d.or();
    endfunction

    nettype logic nt with res;
    nettype nt nt2 with res;
    nettype nt nt3;

    nt2 w2;
    nt3 w3;
    assign w2 = 1;
    assign w3 = 1;
endmodule
