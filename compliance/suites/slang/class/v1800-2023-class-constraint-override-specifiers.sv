
class A;
    constraint :initial a {}
    constraint :final b {}
    constraint d {}
endclass

class B extends A;
    constraint :extends a {}
    constraint :extends b {}
    constraint :extends c {}
    constraint :initial d {}
endclass
