
class PC #(int W = 1); endclass

module m;
    logic [3:0] x;
    logic [7:0] y;
    PC #(2) h;
    typedef int unsigned uint_t;
    initial begin
        y = int unsigned'(x);
        y = int signed'(x);
        y = logic signed'(x);
        y = byte unsigned'(x);

        y = int'(x);
        y = unsigned'(x);
        y = signed'(x);
        y = uint_t'(x);
        h = PC#(2)'(h);
    end
endmodule
