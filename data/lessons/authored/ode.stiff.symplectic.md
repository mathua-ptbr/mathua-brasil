# Integradores simpléticos

Um integrador simplético preserva a área do espaço de fase de um sistema hamiltoniano. Ele não conserva a energia exatamente, mas conserva uma hamiltoniana modificada próxima e, portanto, mantém a energia limitada ao longo de tempos longos.

## Aplicação simplética

Um passo é simplético quando seu jacobiano satisfaz a mesma identidade que um fluxo hamiltoniano. A identidade diz que a aplicação preserva a forma diferencial de grau dois que mede a área orientada no espaço de fase.

## Stormer-Verlet

Para uma hamiltoniana separável, o método alterna um meio impulso proveniente do potencial com um deslocamento completo proveniente do termo cinético e outro meio impulso. Ele é explícito, de segunda ordem e simplético.

## Comportamento em tempos longos

O erro de energia de um método simplético oscila dentro de um limite em vez de crescer linearmente. Um método de Runge-Kutta não simplético da mesma ordem sofre deriva, e é por isso que os métodos simpléticos dominam integrações moleculares e orbitais de longa duração.

Para verificar sua compreensão, escreva a identidade de preservação, separe a hamiltoniana e compare os erros de energia.

Preservar a estrutura geométrica importa mais do que uma ordem elevada quando a integração é executada por milhões de passos.
