
class c;
    rand logic [15:0] a;

    constraint a_c {
        a dist {
            [1:9]    :/ 8,
            [10:100] :/ 8,
            [101:$]  :/ 1
        };
    }
endclass
