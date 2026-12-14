
module m;
    string s;
    real r;
    initial begin
        $sdf_annotate(s);
        $sdf_annotate("sdf", m);
        $sdf_annotate(s, m, "asdf", "test", "TOOL_CONTROL", "1.0:1.0:1.0", "FROM_MTM");
        $sdf_annotate(s, 123);
        $sdf_annotate(s, s);
        $sdf_annotate("top.sdf", m, , , "MAXIMUM");
        $sdf_annotate("top.sdf", , , , , "1.0:1.0:1.0");
        $sdf_annotate("top.sdf", m, r);
        $sdf_annotate(, m);
    end
endmodule
