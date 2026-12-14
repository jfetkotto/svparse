
class C #(int i);
endclass

module m;
    C #(1) c1;
    C #(2) c2;
    initial begin
        c1 = c2;
    end
endmodule
