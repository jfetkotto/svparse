
class xyz;
    covergroup cov1;
        coverpoint does_not_exist.we;
    endgroup

    function new(); cov1 = new; endfunction
endclass

module m;
    covergroup cg1;
        coverpoint later.we;
    endgroup

    struct packed { bit we; } later;
endmodule
