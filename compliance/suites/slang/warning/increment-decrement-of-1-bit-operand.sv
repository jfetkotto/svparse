
module m;
    bit b;
    logic l;
    logic [3:0] v;
    int i;

    initial begin
        b++;   // warn
        ++b;   // warn
        l--;   // warn
        --l;   // warn
        v++;   // ok
        i++;   // ok
    end
endmodule
