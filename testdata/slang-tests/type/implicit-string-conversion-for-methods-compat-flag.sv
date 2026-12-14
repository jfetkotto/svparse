
module m;
    reg [31:0] r;

    function void f(string s);
    endfunction

    task t(string s);
    endtask

    initial begin
        f(r);
        t(r);
        void'($fopen(r, "r"));
    end
endmodule
