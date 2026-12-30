# Correção (solidez) de sistemas de prova

Um sistema de prova formal manipula fórmulas usando axiomas e regras de inferência puramente sintáticos, verificando derivações mecanicamente sem nunca inspecionar um modelo matemático. A correção (solidez) garante que essa maquinaria simbólica nunca mente: toda fórmula derivável de premissas $\Gamma$ ($\Gamma \vdash \varphi$) é genuinamente uma consequência semântica ($\Gamma \models \varphi$). Sem a correção, um sistema de prova poderia derivar contradições a partir de axiomas verdadeiros; com a correção, exibir um único modelo de $\Gamma$ prova imediatamente a consistência sintática de $\Gamma$.

## Derivações sintáticas, axiomas e regras de inferência

Um sistema de prova no **estilo de Hilbert** ou de **dedução natural** especifica axiomas lógicos (tautologias proposicionais, axiomas de quantificadores $\forall x\,\varphi \to \varphi[t/x]$ para $t$ livre para $x$ e axiomas de igualdade) e regras de inferência como o modus ponens ($\varphi, \varphi \to \psi \vdash \psi$) e a generalização universal. Uma **derivação** de $\varphi$ a partir de $\Gamma$ é uma sequência finita (ou árvore) de fórmulas terminando em $\varphi$, em que cada passo é um elemento de $\Gamma$, um axioma lógico ou o resultado da aplicação de uma regra de inferência a passos anteriores. Como as derivações são finitas, $\Gamma \vdash \varphi$ sempre usa apenas um subconjunto finito $\Gamma_0 \subseteq \Gamma$.

## Correção por indução no comprimento da derivação

Para provar que um sistema de prova é correto, verificam-se duas propriedades: todo axioma lógico é logicamente válido, e toda regra de inferência **preserva a verdade** (se as premissas são consequências válidas de suas suposições ativas, a conclusão também é). A indução no comprimento ou na altura da árvore de uma derivação estabelece então $\Gamma \vdash \varphi \implies \Gamma \models \varphi$ para todos $\Gamma$ e $\varphi$. Condições laterais cuidadosas — como $x \notin \mathrm{FV}(\Gamma)$ na generalização universal e $t$ livre para $x$ na instanciação universal — são essenciais para manter válido cada passo indutivo.

## Provas de independência e consistência via modelos

A contrapositiva da correção é o método principal para provar **não demonstrável**: para mostrar $\Gamma \not\vdash \varphi$, basta construir uma única estrutura $\mathcal{M}$ que satisfaça $\Gamma \cup \{\neg\varphi\}$. Do mesmo modo, se uma teoria $T$ admite ao menos um modelo $\mathcal{M} \models T$, então $T$ não pode derivar $\bot$ (qualquer contradição $\psi \land \neg\psi$), logo $T$ é sintaticamente consistente. Verificar os axiomas de um sistema contra modelos finitos ou tabelas-verdade também expõe imediatamente regras candidatas incorretas.

## Definição

Seja $\vdash$ uma relação de derivabilidade formal sobre $\mathrm{Form}(\sigma)$.
1. O sistema de prova $\vdash$ é **correto** (sólido) se, para todo $\Gamma \subseteq \mathrm{Form}(\sigma)$ e todo $\varphi \in \mathrm{Form}(\sigma)$, $\Gamma \vdash \varphi$ implica $\Gamma \models \varphi$.
2. Um conjunto de fórmulas $\Gamma$ é **sintaticamente consistente** se não existe fórmula $\psi$ tal que $\Gamma \vdash \psi$ e $\Gamma \vdash \neg\psi$.
3. Uma regra de inferência $\frac{\varphi_1, \dots, \varphi_k}{\psi}$ é **correta** (preserva a verdade) se $\{\varphi_1, \dots, \varphi_k\} \models \psi$ (ou, para regras com condições laterais sobre suposições ativas, preserva $\Gamma \models \cdot$).

## Teorema

**Teorema da Correção para a Dedução de Primeira Ordem.** Se todo axioma lógico de $\vdash$ é logicamente válido e toda regra de inferência preserva a consequência semântica sob suas condições laterais, então $\Gamma \vdash \varphi$ implica $\Gamma \models \varphi$. Consequentemente, todo conjunto satisfatível de fórmulas $\Gamma$ é sintaticamente consistente.

## Demonstração

Proceda por indução forte no comprimento $n \ge 1$ de uma derivação $\varphi_1, \dots, \varphi_n$ de $\varphi = \varphi_n$ a partir de $\Gamma$. Seja $\mathcal{M}$ uma $\mathcal{L}$-estrutura qualquer e $s \colon \mathrm{Var} \to M$ uma atribuição qualquer que satisfaça todas as fórmulas em $\Gamma$.
- Se $\varphi_n \in \Gamma$, então $\mathcal{M} \models \varphi_n[s]$ por hipótese sobre $(\mathcal{M}, s)$.
- Se $\varphi_n$ é um axioma lógico, então $\models \varphi_n$, logo $\mathcal{M} \models \varphi_n[s]$. Por exemplo, se $\varphi_n$ é $\forall x\,\psi \to \psi[t/x]$ com $t$ livre para $x$, então $\mathcal{M} \models (\forall x\,\psi)[s]$ implica $\mathcal{M} \models \psi[s[x \mapsto \bar{s}(t)]]$, que é igual a $\mathcal{M} \models \psi[t/x][s]$ pelo Teorema da Substituição de Fórmulas.
- Se $\varphi_n$ segue por modus ponens de linhas anteriores $\varphi_i$ e $\varphi_j = (\varphi_i \to \varphi_n)$ ($i, j < n$), a hipótese de indução dá $\mathcal{M} \models \varphi_i[s]$ e $\mathcal{M} \models (\varphi_i \to \varphi_n)[s]$, logo $\mathcal{M} \models \varphi_n[s]$.
- Se $\varphi_n = \forall x\,\varphi_i$ segue por generalização universal com $x \notin \mathrm{FV}(\Gamma)$, então para qualquer $a \in M$, $s[x \mapsto a]$ coincide com $s$ em $\mathrm{FV}(\Gamma)$ e, portanto, satisfaz $\Gamma$; pela hipótese de indução $\mathcal{M} \models \varphi_i[s[x \mapsto a]]$ para todo $a \in M$, o que dá $\mathcal{M} \models (\forall x\,\varphi_i)[s]$.
Por fim, se $\Gamma$ tem um modelo $(\mathcal{M}, s)$ e fosse inconsistente, a correção daria tanto $\mathcal{M} \models \psi[s]$ quanto $\mathcal{M} \models (\neg\psi)[s]$, o que é impossível.

## Exemplo resolvido

Considere uma árvore de derivação no estilo de Hilbert em que todo nó de modus ponens tem 2 premissas, todo nó de generalização universal tem 1 premissa e as folhas são axiomas ou hipóteses. Suponha que uma árvore de derivação use $m = 5$ passos de modus ponens e $u = 3$ passos de generalização universal. Como cada passo de modus ponens aumenta a contagem de folhas em 1 (substituindo 1 conclusão por 2 premissas), enquanto cada passo de generalização unário deixa a contagem de folhas inalterada, a árvore tem $m + 1 = 6$ folhas e $m + u + (m + 1) = 2m + u + 1 = 14$ nós no total. Para verificar a correção de uma afirmação de independência axiomática — por exemplo, mostrar que os axiomas de grupo não derivam a comutatividade $\forall x\,\forall y\,(xy = yx)$ — exibimos o grupo simétrico $S_3$ de ordem 6: todo axioma de grupo vale em $S_3$, enquanto $(12)(23) \neq (23)(12)$, logo, pela correção, a comutatividade é não demonstrável a partir dos axiomas de grupo.

## Contraexemplo

Abandonar a condição lateral da variável própria $x \notin \mathrm{FV}(\Gamma)$ na generalização universal destrói a correção imediatamente. Partindo da premissa $\Gamma = \{P(x)\}$, a generalização irrestrita derivaria $\forall x\,P(x)$ em um passo, afirmando $P(x) \vdash \forall x\,P(x)$. No entanto, em $M = \{0, 1\}$ com $P^{\mathcal{M}} = \{0\}$ e $s(x) = 0$, temos $\mathcal{M} \models P(x)[s]$ e $\mathcal{M} \not\models (\forall x\,P(x))[s]$, refutando $P(x) \models \forall x\,P(x)$.

### Erro comum

Os estudantes às vezes confundem correção ($\Gamma \vdash \varphi \implies \Gamma \models \varphi$) com completude ($\Gamma \models \varphi \implies \Gamma \vdash \varphi$). Um sistema de prova com zero axiomas e zero regras é trivialmente correto (não prova nada falso), mas extremamente incompleto, pois não consegue sequer derivar $P \to P$.

## Conceitos relacionados

Esta aula se baseia em Validade e consequência semântica e em Prova por casos. Ela fornece a base para o teorema da completude de Gödel.
