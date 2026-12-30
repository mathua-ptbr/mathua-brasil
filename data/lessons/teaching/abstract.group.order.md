# Ordem de um Elemento

**Ordem:** A ordem de $g$ é o menor $n > 0$ tal que $g^n = e$ (ou infinita, se não existir). Na notação aditiva, o menor $n > 0$ tal que $ng = 0$.

A definição é o mesmo enunciado nas duas notações, e a forma aditiva é a que se deve ter em mente para $\mathbb{Z}$ e para espaços vetoriais, onde a operação é escrita como adição e o elemento neutro como 0. A ordem mede o comprimento do subgrupo cíclico $\langle g\rangle$ antes de ele se fechar: a lista $e, g, g^2, \dots$ se repete assim que retorna a $e$, de modo que a ordem é o tamanho do subgrupo gerado por um único elemento.

## Resolvido: ordem de 2 em Z_6

Some 2 a si mesmo módulo 6 até atingir 0:
1. $2 + 2 = 4$, ainda diferente de zero.
2. $2 + 2 + 2 = 6 = 0$ mod 6.
3. Três cópias bastam e menos do que isso não bastam, logo a ordem de 2 é 3.

Assim, a ordem é encontrada por operação repetida, parando no primeiro retorno ao elemento neutro.

O mesmo percurso funciona para todo elemento e produz uma fórmula. Em $\mathbb{Z}_n$ o elemento $k$ tem ordem $n/\gcd(n,k)$, porque $mk\equiv0\pmod n$ exatamente quando $n\mid mk$, e o menor $m$ nessas condições é $n/\gcd(n,k)$. Para $n=6$: os elementos 1 e 5 têm ordem 6, pois são coprimos com 6, os elementos 2 e 4 têm ordem 3, o elemento 3 tem ordem 2, e 0 tem ordem 1. As ordens que ocorrem, $1, 2, 3, 6$, são os divisores de 6, o que não é coincidência: a ordem de um elemento sempre divide o tamanho do grupo.

Essa divisibilidade é o teorema de Lagrange lido do outro lado. O subgrupo cíclico $\langle g\rangle$ tem exatamente $\operatorname{ord}(g)$ elementos e está contido em $G$, logo seu tamanho divide $|G|$ por Lagrange, e a ordem do elemento divide a ordem do grupo como consequência. Isso também fornece a versão prática do teste: elevar $g$ a uma potência que seja múltiplo de sua ordem retorna $e$, de modo que só vale a pena testar os divisores de $|G|$.

## Resolvido: uma transposição tem ordem 2

Aplique $(1\,2)$ duas vezes:
1. A primeira aplicação troca 1 e 2.
2. A segunda aplicação os troca de volta: identidade.
3. Logo $(1\,2)$ tem ordem 2, enquanto o 3-ciclo $(1\,2\,3)$ precisa de três aplicações: ordem 3.

Assim, em $S_n$, o tipo de ciclo determina a ordem: tomam-se os comprimentos dos ciclos disjuntos e calcula-se o mmc.

A regra do mmc vale a pena ser vista em um caso em que a resposta não é o comprimento de um ciclo. Considere a permutação $(1\,2)(3\,4\,5)$ em $S_5$: o primeiro ciclo precisa de duas aplicações para se fechar e o segundo precisa de três, então a permutação inteira se fecha quando ambos se fecham, o que ocorre em 6. A ordem é $\operatorname{lcm}(2,3)=6$, e nenhuma potência menor que 6 retorna todos os pontos: após 2, a transposição é a identidade, mas o 3-ciclo se moveu; após 3, o inverso.

Como os comprimentos dos ciclos de um elemento de $S_n$ formam uma partição de $n$, as ordens possíveis são os mmc das partições de $n$. Para $n=5$, essas partições dão $1, 2, 3, 4, 5, 6$, e 6 é a maior ordem, atingida pelo tipo de ciclo $2+3$ acima. A maior ordem em $S_n$ portanto não é $n$ quando $n\ge5$, e cresce como $e^{\sqrt{n\log n}}$, não como $n$.

O mmc também é a razão pela qual o expoente de um grupo pode exceder a ordem de todo elemento. Em um grupo abeliano, a ordem de $gh$ divide $\operatorname{lcm}(\operatorname{ord}g,\operatorname{ord}h)$; em um grupo não abeliano, isso não precisa valer, e o produto de duas involuções pode ter qualquer ordem.

## Ordem infinita

Em $\mathbb Z$ sob adição, $-1$ nunca retorna a 0: $n \cdot (-1) = 0$ somente para $n = 0$. Elementos de ordem infinita geram subgrupos cíclicos infinitos.

O que ordem infinita significa precisamente é que as potências $g^{0}, g^{\pm1}, g^{\pm2}, \dots$ são todas distintas, de modo que a aplicação $k\mapsto g^{k}$ é uma injeção de $\mathbb{Z}$ em $G$, e $\langle g\rangle$ é isomorfo a $\mathbb{Z}$. Um elemento de ordem finita torna a mesma aplicação periódica, com período igual à sua ordem. Um grupo em que todo elemento tem ordem finita é chamado de torção; um grupo sem elemento de ordem infinita é livre de torção; e um grupo pode ter os dois tipos de elemento sem contradição, como $\mathbb{Z}\times\mathbb{Z}_2$.

A distinção importa para o estudo da ordem porque os dois casos se comportam de modo diferente sob toda operação. Um elemento de ordem finita pode ser invertido por uma única potência: se $\operatorname{ord}(g)=n$, então $g^{-1}=g^{n-1}$. Um elemento de ordem infinita não tem tal expressão, e é por isso que o inverso é escrito como símbolo em vez de calculado em $\mathbb{Z}$ e em grupos livres. E um homomorfismo pode colapsar um elemento de ordem infinita em um de ordem finita, mas nunca o contrário: a ordem de $\varphi(g)$ divide a ordem de $g$ sempre que esta última é finita.
