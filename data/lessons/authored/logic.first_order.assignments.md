# Atribuições de variáveis

Uma fórmula aberta como $x + y = z$ não tem valor-verdade em uma estrutura $\mathcal{M}$ até que valores no domínio $M$ sejam atribuídos às suas variáveis livres. As atribuições de variáveis fornecem essa ligação entre os símbolos sintáticos de variáveis e os elementos semânticos do domínio, e suas modificações em um único ponto tornam possível definir a quantificação universal e existencial indutivamente. Compreender como as atribuições avaliam os termos e quando duas atribuições concordam em uma fórmula é essencial para a definição de verdade de Tarski e para o lema da substituição.

## Aplicações de atribuição e denotação de termos

Dada uma $\mathcal{L}$-estrutura $\mathcal{M}$ com domínio $M$, uma **atribuição de variáveis** é uma função $s \colon \mathrm{Var} \to M$. Toda atribuição $s$ se estende de modo único a uma **valoração de termos** $\bar{s} \colon \mathrm{Term}(\sigma) \to M$ definida recursivamente por $\bar{s}(x) = s(x)$ para $x \in \mathrm{Var}$, $\bar{s}(c) = c^{\mathcal{M}}$ para $c \in \mathcal{C}$ e
$$\bar{s}\bigl(f(t_1, \dots, t_n)\bigr) = f^{\mathcal{M}}\bigl(\bar{s}(t_1), \dots, \bar{s}(t_n)\bigr).$$
Quando um termo ou fórmula usa apenas $k$ variáveis livres distintas sobre um domínio finito de tamanho $d$, há $d^k$ atribuições restritas relevantes a inspecionar.

## Atualizações de uma única variável e semântica dos quantificadores

Para interpretar quantificadores sobre uma variável $x$, modificamos uma atribuição em uma única coordenada. Para $s \colon \mathrm{Var} \to M$, uma variável $x \in \mathrm{Var}$ e um elemento $a \in M$, a **atribuição atualizada** $s[x \mapsto a]$ leva $x$ em $a$ e coincide com $s$ em todo $y \neq x$. Atualizar a mesma variável duas vezes sobrescreve a primeira atualização: $(s[x \mapsto a])[x \mapsto b] = s[x \mapsto b]$. Atualizar variáveis distintas comuta: $(s[x \mapsto a])[y \mapsto b] = (s[y \mapsto b])[x \mapsto a]$ sempre que $x \neq y$.

## Coincidência nas variáveis livres e substituição de termos

O valor de um termo $t$ sob $s$ depende unicamente da restrição de $s$ a $\mathrm{Var}(t)$. Consequentemente, substituir um termo $u$ por uma variável $x$ dentro de $t$ corresponde semanticamente a calcular $t$ sob a atribuição modificada $s[x \mapsto \bar{s}(u)]$. Essa ponte semântico-sintática é o Lema da Substituição de Termos, que se estende diretamente às fórmulas sempre que $u$ é livre para $x$.

## Definição

Seja $\mathcal{M}$ uma $\mathcal{L}(\sigma)$-estrutura com domínio $M$. Uma **atribuição de variáveis** em $\mathcal{M}$ é qualquer função $s \colon \mathrm{Var} \to M$. Para $x \in \mathrm{Var}$ e $a \in M$, a **$x$-variante** $s[x \mapsto a] \colon \mathrm{Var} \to M$ é definida por
$$s[x \mapsto a](v) = \begin{cases} a & \text{se } v = x, \\ s(v) & \text{se } v \neq x. \end{cases}$$
A extensão única $\bar{s} \colon \mathrm{Term}(\sigma) \to M$ que satisfaz $\bar{s}(x) = s(x)$, $\bar{s}(c) = c^{\mathcal{M}}$ e $\bar{s}(f(t_1, \dots, t_n)) = f^{\mathcal{M}}(\bar{s}(t_1), \dots, \bar{s}(t_n))$ é a **denotação de termos** sob $s$.

## Teorema

**Lema da Coincidência e da Substituição de Termos.** Seja $\mathcal{M}$ uma $\mathcal{L}$-estrutura, $s, s' \colon \mathrm{Var} \to M$ atribuições de variáveis e $t, u \in \mathrm{Term}(\sigma)$.
1. Se $s(v) = s'(v)$ para todo $v \in \mathrm{Var}(t)$, então $\bar{s}(t) = \bar{s'}(t)$.
2. Para toda variável $x \in \mathrm{Var}$, tomando $a = \bar{s}(u)$ obtém-se $\bar{s}(t[u/x]) = \overline{s[x \mapsto a]}(t)$.

## Demonstração

Demonstram-se (1) e (2) por indução estrutural sobre $t$. Para (2), se $t = c \in \mathcal{C}$, então $c[u/x] = c$ e ambos os lados são iguais a $c^{\mathcal{M}}$. Se $t = y \in \mathrm{Var}$ com $y \neq x$, então $y[u/x] = y$ e $\bar{s}(y) = s(y) = s[x \mapsto a](y)$. Se $t = x$, então $x[u/x] = u$ e $\bar{s}(u) = a = s[x \mapsto a](x)$. Agora suponha $t = f(t_1, \dots, t_n)$ e que (2) vale para cada $t_i$. Como a substituição se distribui sobre os símbolos de função, $t[u/x] = f(t_1[u/x], \dots, t_n[u/x])$, logo
$$\bar{s}(t[u/x]) = f^{\mathcal{M}}\bigl(\bar{s}(t_1[u/x]), \dots, \bar{s}(t_n[u/x])\bigr) = f^{\mathcal{M}}\bigl(\overline{s[x \mapsto a]}(t_1), \dots, \overline{s[x \mapsto a]}(t_n)\bigr) = \overline{s[x \mapsto a]}(t).$$
A parte (1) segue pela mesma indução em três casos, uma vez que $\mathrm{Var}(f(t_1, \dots, t_n)) = \bigcup_{i=1}^n \mathrm{Var}(t_i)$.

## Exemplo resolvido

Trabalhe na estrutura modular $\mathcal{M} = (\mathbb{Z}/7\mathbb{Z}, +, \cdot, 0, 1)$ com a atribuição $s(x) = 3$, $s(y) = 5$ e $s(z) = 2$. Considere o termo $t = x \cdot (y + 1)$ e o termo substituído $u = y + z$. Sob $s$, $\bar{s}(u) = (5 + 2) \bmod 7 = 0$. Atualizar $s$ em $x$ dá $s' = s[x \mapsto 0]$, sob a qual $\bar{s'}(t) = 0 \cdot (5 + 1) \equiv 0 \pmod{7}$. Formar diretamente $t[u/x] = (y + z) \cdot (y + 1)$ e calcular sob $s$ resulta em $(5 + 2)(5 + 1) = 42 \equiv 0 \pmod{7}$, verificando o Lema da Substituição de Termos. Nesse domínio de tamanho 7, uma fórmula com 3 variáveis livres tem $7^3 = 343$ atribuições restritas distintas, e atualizar uma variável percorre 7 variantes.

## Contraexemplo

A identidade de comutatividade $(s[x \mapsto a])[y \mapsto b] = (s[y \mapsto b])[x \mapsto a]$ falha quando $x = y$ e $a \neq b$. Para $M = \{0, 1, 2\}$ com $s(x) = 0$, temos $(s[x \mapsto 1])[x \mapsto 2](x) = 2$, enquanto $(s[x \mapsto 2])[x \mapsto 1](x) = 1$. Em quantificadores aninhados como $\forall x\,\exists x\,(x = c)$, a atualização interna $s[x \mapsto a][x \mapsto b]$ encobre completamente o $a$ externo, e é por isso que o quantificador externo $\forall x$ se torna vazio.

### Erro comum

Um erro comum é pensar que uma atribuição de variáveis é fixada pela própria estrutura $\mathcal{M}$, como um símbolo de constante. As constantes fazem parte da estrutura e nunca variam sob quantificação, enquanto as atribuições são ambientes de avaliação externos que mudam a cada passo de quantificador, permanecendo $\mathcal{M}$ fixa.

## Conceitos relacionados

Esta aula se apoia em Estruturas e interpretações. Ela fornece a base para a satisfação e a verdade de Tarski.
