
class D; endclass
class C;
    rand int x;
    rand string rs;
    string s = "a";
    D d;
    constraint c1 { if (s == "a") x == 1; else x == 2; }
    constraint c2 { (d == null) -> x == 3; }
    constraint c3 { if (rs == "a") x == 1; }
    constraint c4 { s; }
endclass
