
class C;
    rand int a, b;
    constraint c { unique {a, [b:b], [a:b]}; }
endclass
