
module m;
    export "DPI-C" function sv_f;
    export "DPI-C" task     sv_t;

    function void sv_f(int x);
        $display("f %0d", x);
    endfunction

    task sv_t(int x);
        $display("t %0d", x);
    endtask
endmodule
