# Complexidade de espaço

A complexidade de espaço conta as células da fita de trabalho que uma máquina de Turing utiliza. PSPACE reúne os problemas solucionáveis em espaço polinomial e contém NP, pois uma computação polinomial não pode escrever mais do que uma quantidade polinomial de configurações.

## O recurso

O espaço de uma máquina é o número de células da fita que ela visita, excluindo a entrada somente leitura. É permitido reutilizar células, então a contagem é o máximo ao longo da execução.

## Inclusões

\(\mathrm{P}\subseteq\mathrm{NP}\subseteq\mathrm{PSPACE}\). A segunda inclusão vale porque uma computação em tempo polinomial toca apenas uma quantidade polinomial de células.

## Teorema de Savitch

Espaço polinomial não determinístico é igual a espaço polinomial determinístico, então PSPACE é fechado sob não determinismo de uma forma que não se sabe se NP é.

Para verificar sua compreensão, conte as células de trabalho, coloque P dentro de NP e eleve o espaço ao quadrado.

O espaço é um recurso mais tolerante que o tempo porque as configurações podem ser reutilizadas. É por isso que PSPACE contém NP e por que Savitch consegue remover o não determinismo.
