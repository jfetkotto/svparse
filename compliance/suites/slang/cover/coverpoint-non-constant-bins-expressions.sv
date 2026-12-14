
class A;
    int unsigned NUM;

    int unsigned id;

    bit en;

endclass

class B;
    A a;
    event trig;

    covergroup cg (string name) @trig;
        label: coverpoint a.id {
            bins b1 [] = {[0:a.NUM]};
            bins b2 = {a.NUM+1} iff(a.en);
            ignore_bins ig = {a.NUM+1} iff(!a.en);
        }
    endgroup

endclass
