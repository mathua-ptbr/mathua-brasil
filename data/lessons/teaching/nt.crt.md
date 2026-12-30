# Teorema Chinês dos Restos

**Teorema chinês dos restos (TCR):** Se $m_1$ e $m_2$ são coprimos, o sistema

$$x \equiv r_1 \pmod{m_1}, \quad x \equiv r_2 \pmod{m_2}$$

tem solução única módulo $M=m_1m_2$.

O teorema é uma afirmação sobre contagem. Há $m_1$ valores possíveis de $x \pmod{m_1}$ e $m_2$ de $x \pmod{m_2}$, logo há $m_1m_2=M$ pares de restos; há também exatamente $M$ classes residuais módulo $M$. O TCR diz que a aplicação de uma classe ao seu par de restos é uma bijeção, de modo que todo par ocorre exatamente uma vez. A hipótese importa: módulo 4 e 6 os pares não são independentes, e o sistema $x\equiv1\pmod4$, $x\equiv3\pmod6$ não tem solução alguma.

As duas congruências podem ser resolvidas uma de cada vez, e é assim que a construção abaixo funciona: cada congruência contribui com um termo que é 1 módulo o seu próprio módulo e 0 módulo o outro.

## Construindo a Solução

### Módulos Coprimos
A hipótese $\gcd(m_1,m_2)=1$ é essencial. Ela garante coeficientes de Bézout $u,v$ com $um_1+vm_2=1$, que constroem a solução.

Para ver por quê, reduza a primeira congruência módulo qualquer divisor comum $d$ de $m_1$ e $m_2$: ela força $x\equiv r_1\pmod d$, e a segunda força $x\equiv r_2\pmod d$. Se $d>1$ e $r_1\not\equiv r_2\pmod d$, as duas exigências se contradizem e nada resolve o sistema. A coprimalidade faz com que $d=1$ seja o único divisor comum, de modo que não existe tal obstrução, e a metade da unicidade do teorema segue: se $x$ e $x'$ ambos resolvem o sistema, então $m_1\mid x-x'$ e $m_2\mid x-x'$, e como $m_1,m_2$ são coprimos, o produto deles divide $x-x'$.

### Combinando Congruências
Escreva $M_1=M/m_1$, $M_2=M/m_2$. Seja $y_1$ o inverso de $M_1$ módulo $m_1$ e $y_2$ o inverso de $M_2$ módulo $m_2$. Então

$$x = r_1M_1y_1 + r_2M_2y_2 \pmod{M}$$

Cada coeficiente é um interruptor. O número $M_1$ é múltiplo de $m_2$, logo $M_1\equiv0\pmod{m_2}$; e $y_1$ existe precisamente porque $\gcd(M_1,m_1)=1$, de modo que $M_1y_1\equiv1\pmod{m_1}$. Lendo a fórmula módulo cada módulo por vez,

$$x \equiv r_1\cdot1 + r_2\cdot0 \equiv r_1 \pmod{m_1}, \qquad x \equiv r_1\cdot0 + r_2\cdot1 \equiv r_2 \pmod{m_2},$$

que é o par que foi pedido. Vale a pena nomear a identidade: os termos $M_1y_1$ e $M_2y_2$ formam um par de *idempotentes ortogonais* módulo $M$. Cada um é igual ao seu próprio quadrado, eles se anulam mutuamente e somam 1 módulo $M$.

## Exemplo

Resolva $x \equiv 2 \pmod{3}$ e $x \equiv 3 \pmod{5}$.
$M=15$, $M_1=5$, $M_2=3$. Inversos: $5^{-1}\equiv 2 \pmod{3}$, $3^{-1}\equiv 2 \pmod{5}$.
$x = 2\cdot5\cdot2 + 3\cdot3\cdot2 = 20+18=38 \equiv 8 \pmod{15}$. Verificação: $8\equiv2\pmod3$, $8\equiv3\pmod5$.

A verificação precisa ser feita nas duas congruências, porque uma única delas pode ser satisfeita por acaso. A resposta é uma classe, não um número: todo $x=8+15k$ resolve o sistema, e nenhuma outra classe o faz.

Três ou mais congruências são tratadas pela mesma construção com mais termos, ou combinando duas de cada vez: o par acima se reduz a $x\equiv8\pmod{15}$, e uma terceira congruência $x\equiv r_3\pmod{m_3}$ com $\gcd(15,m_3)=1$ é então resolvida contra o módulo 15. Os módulos só precisam ser coprimos dois a dois para que a combinação funcione, não primos dois a dois.

## Por Que Ele É Usado

O TCR transforma uma computação módulo um número grande em várias computações módulo números pequenos, porque a aritmética em cada módulo pequeno é independente e pode ser feita em paralelo. A aplicação clássica é calcular um valor módulo $M$ a partir dos seus restos módulo os fatores de $M$; o passo de reconstrução é a fórmula acima. Ele também é a maneira padrão de provar que $\mathbb{Z}/M\mathbb{Z}\cong\mathbb{Z}/m_1\mathbb{Z}\times\mathbb{Z}/m_2\mathbb{Z}$ como anéis quando $M=m_1m_2$ com fatores coprimos, e essa afirmação é a razão pela qual os restos podem ser combinados.
