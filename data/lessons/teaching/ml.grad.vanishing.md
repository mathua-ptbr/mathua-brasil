# Gradientes que desaparecem e que explodem

**O problema:** A retropropagação multiplica uma derivada local por camada. Se esses fatores forem consistentemente menores que 1, o produto desaparece; se forem consistentemente maiores que 1, ele explode, e de qualquer forma as camadas iniciais aprendem mal.

## Um produto de muitas derivadas

Para uma pilha de camadas, o gradiente da perda em relação a um peso inicial carrega um fator de cada camada posterior a ele. Com fatores de 0,25, dez camadas dão $0,25^{10}$, cerca de um milionésimo; com fatores de 2, dez camadas dão 1024. A profundidade transforma pequenos efeitos por camada em efeitos exponenciais.

## Resolvido: uma pilha de sigmoides

1. Cada sigmoide tem derivada no máximo 0,25.
2. Uma cadeia de cinco dessas camadas contribui com no máximo $0,25^5 \approx 0,001$ para o gradiente.
3. As camadas iniciais, portanto, recebem quase nenhuma atualização, enquanto as últimas camadas continuam aprendendo.

## Remédios: ativações, inicialização, recorte

A ReLU mantém derivada igual a 1 no seu lado positivo e 0 no restante, de modo que não encolhe o produto como a sigmoide faz. As conexões residuais dão ao gradiente um caminho curto de volta às camadas iniciais, uma inicialização cuidadosa mantém a escala por camada próxima de 1, a normalização a estabiliza, e o recorte de gradiente (gradient clipping) limita a norma quando o produto explode.
