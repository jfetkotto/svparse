
class C #(parameter int i = bar);
endclass

class D #(parameter int i = bar);
endclass

module top;
   m #(.T(int), .i(1), .j('{1, 2, 3}), .k(tagged A)) m1();
endmodule

module m;
    parameter type T = struct{int i = foo;};
    parameter T i = foo;
    parameter int j[] = {};
    parameter union tagged {void A; int B;} k = tagged B foo;
    C #(3) c = new;
endmodule
