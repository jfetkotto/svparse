
class C;
    extern task t1();
    extern task t2();
endclass
task automatic C::t1();
endtask
task static C::t2();
endtask
