
module m(input clk, input b);
    logic a1, a2, a3, a4, a5, a6, a7;

    task t1; a1 = 0; endtask
    always_comb a1 = b;
    initial t1();

    task t2; a2 <= 0; endtask
    task t2b; t2(); endtask
    always_ff @(posedge clk) a2 <= b;
    always @(posedge clk) t2b();

    function void f3; a3 = 0; endfunction
    task t3; f3(); endtask
    always_latch if (b) a3 = b;
    initial t3();

    class C;
        int p;
        function void f; a4 = 0; p = 1; endfunction
    endclass
    always_comb a4 = b;
    initial begin C c; c = new; c.f(); end

    // Legal: tasks called by the procedure itself are exempt, and
    // a task called from two procedures doesn't make either one own it.
    task t5; a5 = 0; endtask
    always_comb begin a5 = b; t5(); end

    task t6; a6 = 0; endtask
    always_comb t6();
    always_comb t6();

    task t7; a7 = 0; endtask
    always_comb t7();
    initial t7();
endmodule
