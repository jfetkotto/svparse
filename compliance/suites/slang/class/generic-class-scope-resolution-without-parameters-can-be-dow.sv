
class helper #(type T = int, int P = 3);
    static function int run();
        return P;
    endfunction
endclass

class D #(int r);
    localparam int q = r;
endclass

module top;
    localparam int p1 = helper::run();
    localparam int p2 = helper::P;
    localparam int p3 = D::q;
endmodule
