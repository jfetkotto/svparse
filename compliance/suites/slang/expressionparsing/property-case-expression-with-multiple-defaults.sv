
module m;
    logic a, b, c;
    assert property (case (a) default: b; default: c; endcase);
endmodule
