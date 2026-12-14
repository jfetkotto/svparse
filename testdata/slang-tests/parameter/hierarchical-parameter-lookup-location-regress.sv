
interface I;
    parameter int P = 6;
    function automatic int getP; return P; endfunction
endinterface

module m;
    I i();
    localparam int a = i.getP();
endmodule
