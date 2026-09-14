#include <linux/module.h>
#include <linux/proc_fs.h>
#include <linux/seq_file.h>
#include <linux/sched/signal.h>
#include <linux/sched.h>
#include <linux/mm.h>

MODULE_LICENSE("GPL");
MODULE_AUTHOR("Jared - 202500177");
MODULE_DESCRIPTION("Sonda de Kernel - Proyecto 2 SO1");
MODULE_VERSION("1.0");

#define PROC_NAME "continfo_pr2_so1_202500177"

static int escribir_archivo(struct seq_file *archivo, void *v) {
    struct sysinfo i;
    struct task_struct *task;
    unsigned long total_ram_mb, free_ram_mb, used_ram_mb, total_ram_kb;
    unsigned long rss, vsz, mem_pct;
    
    // 1. Capturar métricas globales de RAM
    si_meminfo(&i);
    total_ram_mb = (i.totalram * i.mem_unit) / (1024 * 1024);
    free_ram_mb = (i.freeram * i.mem_unit) / (1024 * 1024);
    used_ram_mb = total_ram_mb - free_ram_mb;
    total_ram_kb = (i.totalram * i.mem_unit) / 1024;

    // Iniciar el JSON
    seq_printf(archivo, "{\n");
    seq_printf(archivo, "  \"ram\": {\n");
    seq_printf(archivo, "    \"total\": %lu,\n", total_ram_mb);
    seq_printf(archivo, "    \"free\": %lu,\n", free_ram_mb);
    seq_printf(archivo, "    \"used\": %lu\n", used_ram_mb);
    seq_printf(archivo, "  },\n");
    seq_printf(archivo, "  \"procesos\": [\n");

    // 2. Iterar sobre todos los procesos
    bool first_process = true;
    for_each_process(task) {
        if (!first_process) {
            seq_printf(archivo, ",\n");
        }
        first_process = false;

        rss = 0;
        vsz = 0;
        mem_pct = 0;

        // Leer memoria de manera segura si el proceso tiene memoria virtual asignada
        if (task->mm) {
            rss = get_mm_rss(task->mm) << (PAGE_SHIFT - 10); // En KB
            vsz = task->mm->total_vm << (PAGE_SHIFT - 10);   // En KB
            
            // Cálculo de % de Memoria utilizado (multiplicado x100 para evitar decimales flotantes en el kernel)
            if (total_ram_kb > 0) {
                mem_pct = (rss * 100) / total_ram_kb;
            }
        }

        // Ticks de CPU (se permite que sea un número base grande para delegar cálculo)
        unsigned long long cpu_time = task->utime + task->stime;

        // Escribir el objeto JSON por proceso
        seq_printf(archivo, "    {\n");
        seq_printf(archivo, "      \"pid\": %d,\n", task->pid);
        seq_printf(archivo, "      \"name\": \"%s\",\n", task->comm);
        seq_printf(archivo, "      \"vsz\": %lu,\n", vsz);
        seq_printf(archivo, "      \"rss\": %lu,\n", rss);
        seq_printf(archivo, "      \"mem_pct\": %lu,\n", mem_pct);
        seq_printf(archivo, "      \"cpu_pct\": %llu\n", cpu_time);
        seq_printf(archivo, "    }");
    }
    seq_printf(archivo, "\n  ]\n}\n");
    
    return 0;
}

static int al_abrir(struct inode *inode, struct file *file) {
    return single_open(file, escribir_archivo, NULL);
}

// Estructura moderna de operaciones para Kernels 5.6+
static const struct proc_ops operaciones = {
    .proc_open = al_abrir,
    .proc_read = seq_read,
    .proc_lseek = seq_lseek,
    .proc_release = single_release,
};

static int __init iniciar_modulo(void) {
    proc_create(PROC_NAME, 0, NULL, &operaciones);
    printk(KERN_INFO "Modulo %s cargado exitosamente.\n", PROC_NAME);
    return 0;
}

static void __exit limpiar_modulo(void) {
    remove_proc_entry(PROC_NAME, NULL);
    printk(KERN_INFO "Modulo %s removido exitosamente.\n", PROC_NAME);
}

module_init(iniciar_modulo);
module_exit(limpiar_modulo);
