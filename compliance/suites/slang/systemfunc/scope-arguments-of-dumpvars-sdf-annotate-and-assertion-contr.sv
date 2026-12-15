
module child;
    initial begin
        $assertoff(0, child, parent, p1, c2);
        $dumpvars(0, child, parent, p1, c2);
        $sdf_annotate("a.sdf", child);
        $sdf_annotate("a.sdf", parent);
        $sdf_annotate("a.sdf", p1);
        $sdf_annotate("a.sdf", c2);
        $dumpvars(0, v);
    end
endmodule

module parent;
    int v;
    child c1();
    child c2();
endmodule

module top;
    parent p1();
endmodule
