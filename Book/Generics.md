tres pacotes que vamos implementar, fsn, mencache e batch.

Sem Generics todos esses pacotes teriam que ser reescritos

## Solucao 1 - Duplicação

antes dos Generics chegarem na 1.18 em 2022, se precisava de um cache pra guardar u int e uma string, a soluçao era copiar a structure inteira e trocar o tipo da mesma.

A mesma logica precisava de tres implementacoes, qual o problema? Se houvesse um bug de concorrencia você teria que replicar em tudo que faz parte.

## Solucao 2 - interface {} + assertion

Um unico Cache que guarda any. Compila sempre, mas um .(int) no tipo errado s;o explode em runtime, nunca em build.
O problema é que como any aceita tudo eu sempre fico dependente do type assertion

## Generics

um Cache[V any]. Uma implementação, qualquer tipo e o compilador garante em build que o tipo certo entra e sai

# Constraints

## any

. alias de interface, but used like a constraint. Literally accepts any type, is that the Cache[V any] use: don't need do nothging with the value, just save and send

## comparable

. embeded constraint: just types that support == or !=. Necessarily ever that T turn keys of a map[T]

## Interface customizada (type set)
