
module y;
    int v;
    event e;
    function void f0(); endfunction
    function void f1(int i); endfunction
    task t1(int i); endtask
    leaf u();
endmodule

module leaf;
endmodule

module child;
    initial begin
        top.v = 1;
        top.f0();
        top.f1(1);
        top.t1(1);
        -> top.e;
        $printtimescale(top.u);
        $asserton(0, top.u);
        $dumpvars(0, top.u);
    end
endmodule

module x;
    y top();
    child c();
endmodule

module top;
    string v;
    int e;
    int u;
    function void f0(int i, int j); endfunction
    function void f1(int i, int j); endfunction
    task t1(int i, int j); endtask
    x x();
endmodule
