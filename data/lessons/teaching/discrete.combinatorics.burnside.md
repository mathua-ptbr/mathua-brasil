# Lema de Burnside

## Simetria e órbitas

Quando configurações são consideradas iguais a menos de rotação ou reflexão, os objetos de interesse são órbitas de uma ação de grupo. O lema de Burnside conta órbitas calculando a média do número de configurações fixadas por cada elemento do grupo.

O grupo é geralmente um grupo cíclico de rotações ou um grupo diedral de rotações e reflexões. Cada elemento permuta as posições, e uma configuração é fixada quando toda posição recebe a mesma cor que sua imagem.

A média é feita sobre os elementos do grupo, não sobre as configurações, e é isso que torna a contagem tratável.

## Configurações fixadas

Uma rotação de n posições em d passos divide as posições em ciclos de comprimento n dividido pelo máximo divisor comum de n e d. Uma coloração é fixada por essa rotação exatamente quando todo ciclo é constante.

Com k cores, uma rotação com c ciclos fixa, portanto, k elevado a c configurações. As reflexões exigem contagens de ciclos separadas, porque sua estrutura de ciclos difere da das rotações.

Listar a contagem de ciclos para cada elemento do grupo é o principal passo computacional.

## Contando as órbitas

Some as contagens de configurações fixadas sobre todos os elementos do grupo e divida pelo tamanho do grupo. Para rotações, o tamanho do grupo é n; para o grupo diedral completo, é 2n.

O resultado é sempre um número inteiro, o que é uma verificação útil da aritmética. Casos pequenos, como um quadrado com duas cores, podem ser conferidos desenhando as órbitas.

O lema de Burnside é a ponte entre ações de grupo e problemas comuns de contagem.
