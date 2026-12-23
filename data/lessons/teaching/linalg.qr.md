# Decomposição QR

**Decomposição QR:** $A = QR$ com $Q$ ortogonal ($Q^TQ = I$) e $R$ triangular superior. Via Gram-Schmidt ou reflexões de Householder; a diagonal de $R$ é positiva por convenção. Ela resolve mínimos quadrados como $Rx = Q^Tb$, mais estável que as equações normais.

## Resolvido: normalizar (1,1)

Primeiro passo de Gram-Schmidt em $A = [[1,1],[1,0]]$:
1. Tome $a_1 = (1, 1)$.
2. Norma: $\|(1,1)\| = \sqrt{2}$.
3. Então $q_1 = (1,1)/\sqrt{2}$: divida pelo comprimento recém-calculado.

Assim, a ortonormalização é normalizar à medida que se avança; cada $q$ é um vetor unitário por construção.

## Resolvido: contar as entradas de R

Para $R$ triangular superior $2 \times 2$:
1. Diagonal: 2 entradas.
2. Acima da diagonal: 1 entrada.
3. Então 3 entradas possivelmente não nulas; os zeros abaixo da diagonal são estruturais.

Assim, a triangularidade é uma promessa de esparsidade: metade da matriz são zeros conhecidos.

## Substituição regressiva

$Rx = Q^Tb$ resolve de baixo para cima (substituição regressiva), já que $R$ é triangular superior. As reflexões de Householder calculam a mesma fatoração de forma mais estável que o Gram-Schmidt clássico.
