
class C;
endclass

module m;
    C c;
    int i = !new;
    int k;
    initial begin
        k = c.randomize with { local::unique; };
        k = c.randomize with { local::new; };
        k = c.randomize with { local::local; };
        k = new.foo;
    end
endmodule
