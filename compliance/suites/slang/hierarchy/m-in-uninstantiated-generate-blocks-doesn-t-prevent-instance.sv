
module leaf #(parameter int W = 4);
    if (W == 4) begin : g_ok
    end
    else begin : g_bad
        $error("%m: invalid width");
        localparam string s = $sformatf("%m");
    end
endmodule

module mid;
    leaf a();
endmodule

module top;
    mid m1();
    mid m2();
endmodule
