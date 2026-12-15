
class base;
    int i;
endclass

class derived extends base;
    covergroup extends i;
    endgroup

    covergroup extends a;
    endgroup
endclass
