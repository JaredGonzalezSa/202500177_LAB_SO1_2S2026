#!/usr/bin/python3
from bcc import BPF
import sys

# 1. Código eBPF en C
bpf_text = """
#include <uapi/linux/ptrace.h>
#include <linux/sched.h>

// Estructura para enviar a espacio de usuario
struct data_t {
    u32 pid_emisor;
    u32 pid_receptor;
    u32 signal;
};

BPF_PERF_OUTPUT(events);

// Interceptamos la syscall sys_kill usando tracepoints (más seguro y estable)
TRACEPOINT_PROBE(syscalls, sys_enter_kill) {
    struct data_t data = {};
    
    // Obtenemos quién envía la señal
    data.pid_emisor = bpf_get_current_pid_tgid() >> 32;
    
    // Obtenemos a quién va dirigida (args->pid) y qué señal es (args->sig)
    data.pid_receptor = args->pid;
    data.signal = args->sig;
    
    events.perf_submit(args, &data, sizeof(data));
    return 0;
}
"""

# 2. Compilar e Inyectar en el Kernel
b = BPF(text=bpf_text)

# 3. Función para procesar los eventos capturados
def print_event(cpu, data, size):
    event = b["events"].event(data)
    # Filtrar solo señales de terminación (SIGTERM=15, SIGKILL=9)
    if event.signal == 9 or event.signal == 15:
        # Imprimir en formato CSV para que Go lo lea fácil
        print(f"{event.pid_emisor},{event.pid_receptor},{event.signal}")
        sys.stdout.flush()

b["events"].open_perf_buffer(print_event)

# Loop infinito escuchando al Kernel
while True:
    try:
        b.perf_buffer_poll()
    except KeyboardInterrupt:
        exit()