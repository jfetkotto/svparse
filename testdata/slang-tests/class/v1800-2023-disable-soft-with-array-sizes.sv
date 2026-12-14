
class A;
    rand int b[];
    constraint C {
        disable soft b.size;
        disable soft b.size();
    }
endclass
