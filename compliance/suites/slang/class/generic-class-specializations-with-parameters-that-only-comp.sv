
class C #(parameter p = 1);
    static function int f();
        return $bits(p);
    endfunction
endclass

class R #(parameter real p = 1.0);
    static function real f();
        return $atan2(p, -1.0);
    endfunction
endclass

module m;
    localparam int i1 = C #(4'd1)::f();
    localparam int i2 = C #(8'd1)::f();
    localparam real r1 = R #(0.0)::f();
    localparam real r2 = R #(-0.0)::f();

    C #(4'd1) c1;
    C #(8'd1) c2;
    C #(4'd1) c3;
    initial begin
        c1 = c2;
        c1 = c3;
    end
endmodule
