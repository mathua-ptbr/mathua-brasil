# Teorias decidíveis e completas

Um sonho central da lógica do século XX — o *Entscheidungsproblem* de Hilbert — era construir um algoritmo que decidisse se qualquer afirmação matemática dada decorre de uma lista de axiomas. Embora Church e Turing tenham provado que a validade de primeira ordem é indecidível em geral, muitas teorias matemáticas ricas são **decidíveis**: um algoritmo para em toda sentença $\sigma$ e informa corretamente se $T \models \sigma$. A completude e a axiomatizabilidade recursiva interagem de modo notável aqui: sempre que uma teoria é simultaneamente recursivamente enumerável e completa, a completude por si só transforma a semidecidibilidade das provas em um procedimento de decisão total.

## Completude, axiomatizabilidade recursiva e decidibilidade

Seja $T$ uma teoria de primeira ordem consistente em uma assinatura computável $\mathcal{L}$.
- $T$ é **completa** se, para toda $\mathcal{L}$-sentença $\sigma$, ou $T \models \sigma$ ou $T \models \neg\sigma$.
- $T$ é **recursivamente (computavelmente) axiomatizável** se existe um conjunto computável de sentenças $\Sigma$ com as mesmas consequências que $T$ (equivalentemente, o conjunto de teoremas $\mathrm{Cn}(T) = \{\sigma : T \vdash \sigma\}$ é recursivamente enumerável).
- $T$ é **decidível** se $\mathrm{Cn}(T)$ é um conjunto computável (recursivo) de sentenças: um algoritmo que para decide a pertinência $\sigma \in \mathrm{Cn}(T)$.

## Teorias completas recursivamente axiomatizáveis são decidíveis

O Teorema da Completude de Gödel implica que, para qualquer teoria recursivamente axiomatizável $T$, o conjunto de teoremas $\mathrm{Cn}(T)$ é recursivamente enumerável: enumeram-se sistematicamente todas as derivações finitas a partir de $\Sigma$ e produzem-se suas conclusões. Se $T$ é também **completa**, então, para toda sentença $\sigma$, *ou* $\sigma$ *ou* $\neg\sigma$ acaba aparecendo nessa enumeração! Executar o enumerador de provas até a primeira ocorrência de $\sigma$ ou $\neg\sigma$ tem parada garantida, o que fornece um algoritmo de decisão. Combinar isso com o teste de Łoś-Vaught prova imediatamente a decidibilidade de DLO, $\mathrm{ACF}_p$ e $\mathrm{ACF}_0$.

## Eliminação efetiva de quantificadores e contagens finitas de completamentos

Mesmo sem completude, a **eliminação efetiva de quantificadores** decide uma teoria $T$ sempre que as sentenças atômicas são decidíveis: calcula-se o equivalente livre de quantificadores $\psi$ de uma sentença $\sigma$ e avalia-se $\psi$ diretamente. Por exemplo, a aritmética de Presburger $\mathrm{Th}(\mathbb{Z}, 0, 1, +, <)$ e os corpos reais fechados de Tarski $\mathrm{RCF}$ são decidíveis via QE efetiva. Quando uma teoria $T$ é *incompleta* com $k$ escolhas independentes de axiomas (produzindo $2^k$ extensões completas consistentes), acrescentar um número finito de sentenças decisoras pode levar de uma teoria incompleta a cada um de seus completamentos completos decidíveis.

## Definição

Seja $T$ uma teoria em uma linguagem de primeira ordem computável $\mathcal{L}$ (fixada sob uma numeração de Gödel padrão das fórmulas).
1. $T$ é **recursivamente axiomatizável** se, e somente se, existe um conjunto computável $\Sigma \subseteq \mathrm{Sent}(\mathcal{L})$ tal que $\mathrm{Cn}(T) = \mathrm{Cn}(\Sigma)$.
2. $T$ é **decidível** se, e somente se, $\mathrm{Cn}(T)$ é um conjunto computável; caso contrário, $T$ é **indecidível**.
3. $T$ é **essencialmente indecidível** se, e somente se, toda extensão consistente $T' \supseteq T$ na mesma linguagem é indecidível.

## Teorema

**Decidibilidade das teorias completas recursivamente axiomatizáveis.** Se uma teoria de primeira ordem consistente $T$ em uma linguagem computável é simultaneamente recursivamente axiomatizável e completa, então $T$ é decidível.

## Demonstração

Seja $\Sigma$ um conjunto de axiomas computável com $\mathrm{Cn}(\Sigma) = \mathrm{Cn}(T)$. Como $\mathcal{L}$ é computável e as regras de dedução de primeira ordem são mecanicamente verificáveis, o predicado $\mathrm{Proof}_\Sigma(d, \varphi)$ ("$d$ codifica uma derivação válida de primeira ordem de $\varphi$ a partir de premissas em $\Sigma$") é computável. Dada qualquer $\mathcal{L}$-sentença de entrada $\sigma$, execute o seguinte algoritmo: percorra os inteiros $d = 0, 1, 2, \dots$ em ordem; se $\mathrm{Proof}_\Sigma(d, \sigma)$ vale, pare e produza SIM; se $\mathrm{Proof}_\Sigma(d, \neg\sigma)$ vale, pare e produza NÃO. Como $T$ é completa, ou $T \models \sigma$ ou $T \models \neg\sigma$. Pelo Teorema da Completude de Gödel, ou $\Sigma \vdash \sigma$ ou $\Sigma \vdash \neg\sigma$, de modo que algum $d \in \mathbb{N}$ testemunha um dos dois predicados e a busca sempre termina. Como $T$ é consistente, $\sigma$ e $\neg\sigma$ não podem ser ambas demonstráveis, então a saída é unicamente SIM se, e somente se, $\sigma \in \mathrm{Cn}(T)$. Logo, $\mathrm{Cn}(T)$ é computável.

## Exemplo resolvido

Considere a teoria $\mathrm{ACF}$ de todos os corpos algebricamente fechados (com característica não especificada) em contraste com $\mathrm{ACF}_p$ (característica $p$ fixada). Cada $\mathrm{ACF}_p$ ($p = 0$ ou primo) é recursivamente axiomatizável (axiomas de corpo, raízes de polinômios mônicos e axiomas de característica) e $\aleph_1$-categórica sem modelos finitos, logo completa pelo teste de Łoś-Vaught e, portanto, **decidível**! E quanto ao próprio $\mathrm{ACF}$? Ele é incompleto (a sentença $1 + 1 = 0$ é independente), mas ainda assim é decidível: pelo princípio de transferência de Lefschetz, uma sentença vale em $\mathrm{ACF}_0$ se, e somente se, vale em $\mathrm{ACF}_p$ para todos os primos $p$ suficientemente grandes, e verificar $\mathrm{ACF}_0$ mais os finitos primos excluídos decide $\mathrm{ACF}$. Em uma teoria finita com $k = 4$ sentenças mutuamente independentes $\alpha_1, \dots, \alpha_4$, especificar um valor de verdade para cada uma produz $2^4 = 16$ extensões completas distintas.

## Contraexemplo

Completude *sem* axiomatizabilidade recursiva não implica decidibilidade. A aritmética verdadeira $T = \mathrm{Th}(\mathbb{N}, 0, S, +, \cdot)$ é trivialmente **completa** (toda sentença aritmética é verdadeira ou falsa no modelo padrão $\mathbb{N}$). No entanto, pelo Teorema da Indefinibilidade de Tarski (e pelo Primeiro Teorema da Incompletude de Gödel), $\mathrm{Th}(\mathbb{N})$ não é sequer recursivamente enumerável, muito menos decidível. Abandonar a completude também quebra o teorema: a aritmética de Robinson $Q$ e a aritmética de Peano $\mathrm{PA}$ são recursivamente axiomatizáveis (de fato, $Q$ é finitamente axiomatizada), mas ambas são indecidíveis.

### Erro comum

Estudantes frequentemente afirmam que "toda teoria decidível deve ser completa". Isso é falso: a teoria de todos os corpos algebricamente fechados $\mathrm{ACF}$ e a teoria das álgebras booleanas são ambas *incompletas* e, ainda assim, *decidíveis* (por exemplo, via eliminação efetiva de quantificadores ou invariantes finitos). Completude mais axiomatizabilidade recursiva é uma condição suficiente para a decidibilidade, não necessária.

## Conceitos relacionados

Esta aula se baseia no teorema da completude de Gödel e em Linguagens decidíveis e indecidíveis.
