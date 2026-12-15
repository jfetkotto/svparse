
class C;
endclass

module m;
    event e1, e2;
    chandle h1, h2;
    C c1, c2;
    real r;
    logic [3:0] l;
    logic b;

    initial begin
        b = e1 == e2;
        b = e1 === null;
        b = l ==? 4'b1x0z;
        b = e1 ==? e2;
        b = e1 !=? null;
        b = h1 ==? h2;
        b = c1 !=? c2;
        b = r ==? 1.0;
    end
endmodule
