# Grupos Simples

**Grupo simples:** Um grupo não trivial $G$ é simples se seus únicos subgrupos normais são $\{e\}$ e o próprio $G$. A simplicidade é o análogo, para grupos, da primalidade: o grupo não pode ser decomposto em um subgrupo normal não trivial e um quociente.

## Nenhum subgrupo normal próprio não trivial

Para provar que um grupo é simples, mostre que qualquer subgrupo normal é trivial. Para refutar a simplicidade, um contraexemplo é suficiente: um subgrupo normal estritamente entre $\{e\}$ e $G$. Os grupos abelianos fornecem a primeira família de exemplos, pois todo subgrupo de um grupo abeliano é normal.

## Resolvido: Z_7 é simples e Z_6 não é

1. Os subgrupos de $Z_7$ correspondem aos divisores de 7: apenas 1 e 7. Logo, $Z_7$ não tem subgrupo próprio não trivial, portanto não tem subgrupo normal próprio não trivial.
2. Os divisores de 6 fornecem o subgrupo $\{0, 3\}$ de ordem 2 dentro de $Z_6$.
3. Como $Z_6$ é abeliano, esse subgrupo é normal, logo $Z_6$ não é simples.

Em geral, um grupo cíclico é simples exatamente quando sua ordem é prima.

## O menor grupo simples não abeliano

O grupo alternado $A_5$, de ordem 60, é o menor grupo simples não abeliano. Todo grupo não abeliano menor possui um subgrupo normal próprio não trivial. Os grupos simples, portanto, começam com os grupos cíclicos $Z_p$ de ordem prima e o grupo alternado $A_5$.
