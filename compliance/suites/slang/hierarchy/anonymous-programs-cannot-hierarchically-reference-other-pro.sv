
program;
    function int f; return top.pi.v; endfunction
    task t2; top.pi.t(); endtask
    function int g; return top.pi.LIMIT; endfunction
    function int h; return 1; endfunction
endprogram

program p #(parameter int LIMIT = 2);
    int v;
    task t; endtask
    initial $display(top.pi2.v);
endprogram

module top;
    p pi();
    p pi2();
endmodule
