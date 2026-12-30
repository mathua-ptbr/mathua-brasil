# Identidade de Bézout

**Identidade de Bézout:** Para inteiros $a$ e $b$ com $\gcd(a,b)=d$, existem inteiros $x$ e $y$ tais que

$$ax + by = d$$

Além disso, o conjunto $\{ax+by : x,y \in \mathbb{Z}\}$ é exatamente o conjunto dos múltiplos de $d$.

A identidade é uma afirmação de existência com uma prova construtiva: o algoritmo de Euclides estendido produz $x$ e $y$, e o faz no mesmo número de passos que o algoritmo simples leva. A segunda parte é a que carrega o peso nas demonstrações. Ela diz que nenhuma combinação de $a$ e $b$ pode ser menor que $d$ a menos que seja 0, então $d$ é o *menor valor positivo* que a expressão pode assumir, e é por isso que os coeficientes de Bézout são o certificado natural de um MDC.

## O MDC como Combinação Linear

### Encontrando os Coeficientes
O algoritmo de Euclides estendido encontra $x$ e $y$ juntamente com $d$.
Para $a=12$ e $b=8$: $\gcd(12,8)=4$. De fato, $12(1)+8(-1)=4$. Também $12(-1)+8(2)=4$.

A execução para 12 e 8 tem dois passos: $12=8\cdot1+4$ e $8=4\cdot2+0$, então o último resto não nulo é 4. Voltando pela primeira linha, $4=12-8\cdot1$, o que fornece diretamente $x=1$, $y=-1$. O par não é único: somar $8t$ a $x$ e subtrair $12t$ de $y$ deixa a expressão inalterada, então todo $(1+8t,\,-1-12t)$ funciona, e $(1+8(-1),-1+12)=( -7,\,11)$ é a mesma identidade escrita com um primeiro coeficiente menor.

### Menor Combinação Positiva
O menor valor positivo de $ax+by$ é $d$. Qualquer combinação maior é um múltiplo de $d$.

A prova é uma divisão. Toda combinação é divisível por $d$, porque $d$ divide tanto $a$ quanto $b$; logo os valores positivos formam um conjunto de múltiplos de $d$, e basta mostrar que o próprio $d$ é um deles. Seja $s$ o menor valor positivo de $ax+by$. Dividindo $a$ por $s$ obtemos $a=qs+r$ com $0\le r<s$, e

$$r = a - qs = a - q(ax_0+by_0) = a(1-qx_0) + b(-qy_0),$$

então $r$ é ele próprio uma combinação. Se $r$ fosse positivo, seria uma combinação menor que $s$, o que contradiz a minimalidade, então $r=0$ e $s\mid a$. A mesma divisão de $b$ por $s$ dá $s\mid b$, então $s$ é um divisor comum de $a$ e $b$; e como $d$ é o maior deles, $d\le s$. Como toda combinação, incluindo $s$, é um múltiplo de $d$, também $d\mid s$, logo $s=d$.

## Exemplo

Encontre inteiros $x,y$ com $27x+18y=\gcd(27,18)=9$.
Como $27=18\cdot1+9$ e $18=9\cdot2$, voltando: $9=27-18\cdot1$, então $x=1$, $y=-1$.

Uma execução mais longa mostra o que o algoritmo faz com os quocientes. Tome $a=240$ e $b=46$:

$$240=46\cdot5+10,\qquad 46=10\cdot4+6,\qquad 10=6\cdot1+4,\qquad 6=4\cdot1+2,\qquad 4=2\cdot2+0.$$

O MDC é 2, o último resto não nulo. Subindo uma linha de cada vez,

$$2=6-4,\qquad 4=10-6,\qquad 6=46-10\cdot4,\qquad 10=240-46\cdot5,$$

e substituindo de baixo para cima,

$$2 = 6 - (10-6) = 2\cdot6 - 10 = 2(46-10\cdot4) - 10 = 2\cdot46 - 9\cdot10 = 2\cdot46 - 9(240-46\cdot5) = 47\cdot46 - 9\cdot240.$$

Assim, $240(-9) + 46(47) = 2$. Os coeficientes podem ser maiores que qualquer uma das entradas, e é por isso que a identidade é enunciada para inteiros e não para naturais.

## Aplicação: Inversos

Se $\gcd(a,m)=1$, Bézout fornece $ax+my=1$, então $ax \equiv 1 \pmod{m}$ e $x$ é o inverso modular de $a$.

Essa redução é a razão pela qual o algoritmo estendido é a forma padrão de inverter um elemento módulo um primo, e por que o inverso existe exatamente quando o MDC é 1: se $d>1$, então toda combinação $ax+my$ é um múltiplo de $d$, logo nenhuma dessas combinações pode ser igual a 1.

A mesma identidade é o motor por trás da construção do teorema chinês dos restos. Ali, $m_1$ e $m_2$ são coprimos, Bézout produz $u$ e $v$ com $um_1+vm_2=1$, e o par $(um_1,\,vm_2)$ é a decomposição idempotente de 1 que a fórmula de reconstrução utiliza.
