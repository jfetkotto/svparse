
interface class I;
endclass

class C implements I;
    rand bit [3:0] v;
    constraint c { v < 8; }
endclass

module m;
    C c = new;
    I h = c;
    int i;

    initial begin
        i = h.randomize();
        h.pre_randomize();
        h.post_randomize();
        h.srandom(1);

        // Errors
        h.rand_mode(0);
        h.constraint_mode(0);
    end
endmodule
