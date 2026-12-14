
module leaf;
    localparam string s = $sformatf("%m");
    function automatic string f; return $sformatf("%m"); endfunction
    localparam string t = f();
    if (s == "top.m1.a") begin : g1
    end
    else begin : g2
    end
endmodule

module elab;
    $info("%m");
    function automatic int f; $info("fn %m"); return 1; endfunction
    localparam int t = f();
endmodule

module mid;
    leaf a();
    elab e();
endmodule

module other;
    function automatic string f; return $sformatf("%l"); endfunction
    localparam string t = f();
endmodule

module proc;
    int i;
    initial if ($sformatf("%m") == "top.p1") i = 1;
endmodule

module top;
    mid m1();
    mid m2();
    other o1();
    other o2();
    proc p1();
    proc p2();
endmodule
