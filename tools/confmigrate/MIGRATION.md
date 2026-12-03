# Migración de configuración

D57 define las secciones en config/README.md. Revisar la salida de confmigrate antes de usarla: solo convierte estructura. Los campos internos, defaults y rupturas de cada adaptador se revisan en L11–L17. No existe una fuente compatible que siga leyendo las listas heredadas. Kafka único heredado pasa a kafka.instances.default (precisión aprobada). No se reemplaza automáticamente el archivo de entrada.
