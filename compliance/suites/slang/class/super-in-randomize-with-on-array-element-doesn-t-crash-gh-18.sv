
class C;
    rand bit [7:0] val;
endclass
module t;
    C od[2];
    initial begin
        automatic int i = 0;
        od[0] = new();
        od[1] = new();
        assert(od[i].randomize() with {
            super.x;
        });
    end
endmodule
