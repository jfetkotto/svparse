
module m;
    string s, fmt;
    int i;
    logic [8*32:1] v;
    real r;
    initial begin
        // Valid uses.
        i = $value$plusargs("TEST=%d", i);
        i = $value$plusargs("TEST=%0D", v);
        i = $value$plusargs("TEST=%h", i);
        i = $value$plusargs("TEST=%X", i);
        i = $value$plusargs("TEST=%o", i);
        i = $value$plusargs("TEST=%b", v);
        i = $value$plusargs("FREQ=%f", r);
        i = $value$plusargs("FREQ=%e", r);
        i = $value$plusargs("FREQ=%G", r);
        i = $value$plusargs("NAME=%s", s);
        i = $value$plusargs("NAME=%s", v);
        i = $value$plusargs("PCT%%=%d", i);
        i = $value$plusargs(fmt, i);

        // Invalid uses.
        i = $value$plusargs("TEST=%c", i);
        i = $value$plusargs("TEST=%m", s);
        i = $value$plusargs("TEST=%q", i);
        i = $value$plusargs("TEST=", i);
        i = $value$plusargs("TEST=%d,%d", i);
        i = $value$plusargs("NAME=%s", r);
    end
endmodule
